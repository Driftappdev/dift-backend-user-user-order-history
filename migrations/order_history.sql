CREATE TABLE IF NOT EXISTS order_history (
  order_id      VARCHAR(64) PRIMARY KEY,
  user_id       VARCHAR(64) NOT NULL,
  service_type  VARCHAR(100) NOT NULL,
  service_name  VARCHAR(150) NOT NULL,

  amount        NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
  currency      VARCHAR(3) NOT NULL,

  status        VARCHAR(50) NOT NULL,
  description   TEXT,

  created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_order_history_user_id
ON order_history(user_id);

CREATE INDEX IF NOT EXISTS idx_order_history_created_at
ON order_history(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_order_history_user_created_at
ON order_history(user_id, created_at DESC);
