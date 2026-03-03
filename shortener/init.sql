CREATE TABLE short_urls
(
    id         BIGSERIAL PRIMARY KEY,
    code       TEXT        NOT NULL UNIQUE,
    long_url   TEXT        NOT NULL,
    url_hash   BYTEA       NOT NULL, -- e.g., SHA-256 of canonicalized long_url
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Helps search
CREATE UNIQUE INDEX short_urls_url_hash_uq ON short_urls (url_hash);

CREATE UNIQUE INDEX short_urls_url_hash_uq ON short_urls (code);