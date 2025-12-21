CREATE TABLE IF NOT EXISTS strategy_calculation (
                                      id BIGSERIAL PRIMARY KEY,
                                      global_id TEXT NOT NULL,
                                      app_number TEXT NOT NULL,
                                      calculated_at TIMESTAMPTZ NOT NULL,
                                      valid_till TIMESTAMPTZ NOT NULL,
                                      request_json JSONB NOT NULL,
                                      response_json JSONB NOT NULL
);

CREATE INDEX idx_strategy_calc_global_id
    ON strategy_calculation (global_id);