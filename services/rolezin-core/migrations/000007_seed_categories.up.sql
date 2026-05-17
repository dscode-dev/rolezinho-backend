-- Seed inicial de categorias. Pode ser gerenciado depois via admin.

INSERT INTO categories (slug, name, icon, color, position) VALUES
  ('funk',     'Funk',     'music_note',       '#00C6FB', 10),
  ('party',    'Festa',    'celebration',      '#FF3D7F', 20),
  ('bar',      'Bar',      'local_bar',        '#9B30FF', 30),
  ('beach',    'Praia',    'beach_access',     '#00FFA3', 40),
  ('food',     'Gastro',   'restaurant',       '#FFC857', 50),
  ('outdoor',  'Outdoor',  'hiking',           '#00FFA3', 60),
  ('festival', 'Festival', 'festival',         '#FF2E9A', 70)
ON CONFLICT (slug) DO NOTHING;
