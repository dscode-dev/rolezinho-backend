package rabbitmq

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog"
)

// EventType nominal dos eventos publicados pelo Core.
type EventType string

const (
	EventSocialFollowCreated      EventType = "social.follow.created"
	EventSocialFollowRemoved      EventType = "social.follow.removed"
	EventCreated                  EventType = "event.created"
	EventUpdated                  EventType = "event.updated"
	EventParticipationJoined      EventType = "event.participation.joined"
	EventParticipationLeft        EventType = "event.participation.left"
)

// Envelope padrão (mesmo formato do Edge).
type Envelope struct {
	EventID    string    `json:"event_id"`
	EventType  EventType `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	Producer   string    `json:"producer"`
	Version    int       `json:"version"`
	TraceID    string    `json:"trace_id,omitempty"`
	Payload    any       `json:"payload"`
}

// Publisher é fail-open: se o broker estiver fora, loga e segue. Em V2
// trocamos por outbox table + worker pra garantia at-least-once.
type Publisher struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	exchange string
	log      zerolog.Logger
	mu       sync.Mutex
}

func NewPublisher(url, exchange string, log zerolog.Logger) (*Publisher, error) {
	if url == "" {
		return nil, nil
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	if err := ch.ExchangeDeclare("rolezin.dlx", "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	return &Publisher{conn: conn, channel: ch, exchange: exchange, log: log}, nil
}

func (p *Publisher) Publish(ctx context.Context, t EventType, payload any, traceID string) {
	if p == nil || p.channel == nil {
		return
	}
	env := Envelope{
		EventID:    uuid.NewString(),
		EventType:  t,
		OccurredAt: time.Now().UTC(),
		Producer:   "rolezin-core",
		Version:    1,
		TraceID:    traceID,
		Payload:    payload,
	}
	body, err := json.Marshal(env)
	if err != nil {
		p.log.Warn().Err(err).Str("event_type", string(t)).Msg("marshal event failed")
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	pubCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := p.channel.PublishWithContext(pubCtx, p.exchange, string(t), false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		MessageId:    env.EventID,
		DeliveryMode: amqp.Persistent,
		Timestamp:    env.OccurredAt,
	}); err != nil {
		p.log.Warn().Err(err).Str("event_type", string(t)).Msg("rabbit publish failed")
	}
}

func (p *Publisher) Close() error {
	if p == nil {
		return nil
	}
	if p.channel != nil {
		_ = p.channel.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
