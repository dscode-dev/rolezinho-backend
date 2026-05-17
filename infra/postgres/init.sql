-- Extensões necessárias antes das migrations.
-- Não cria tabelas aqui — só prepara o banco.
--
-- pgcrypto: gen_random_uuid() para IDs.
-- citext:    handle e email case-insensitive.
-- earthdistance + cube: cálculo de proximidade geográfica antes de o
--                       backend adotar PostGIS (que é mais robusto, mas
--                       traz peso operacional desnecessário pra V1).

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;
