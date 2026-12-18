-- Rate-limit policies for individual API routes
CREATE TABLE IF NOT EXISTS rate_limit_policies (
    id SERIAL PRIMARY KEY,

    route_pattern VARCHAR(255) NOT NULL,
    http_method VARCHAR(12) NOT NULL DEFAULT '*',

    identity_type VARCHAR(20) NOT NULL
        CHECK (identity_type IN ('api_key', 'ip')),

    algorithm VARCHAR(30) NOT NULL
        CHECK (
            algorithm IN (
                'token_bucket',
                'sliding_window',
                'leaky_bucket',
                'fixed_window'
            )
        ),

    rate_limit INT NOT NULL CHECK (rate_limit > 0),
    window_seconds INT NOT NULL CHECK (window_seconds > 0),
    burst INT NOT NULL DEFAULT 0 CHECK (burst >= 0),

    enabled BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT unique_route_policy
        UNIQUE (route_pattern, http_method, identity_type)
);

-- Index for retrieving enabled policies
CREATE INDEX IF NOT EXISTS idx_rate_limit_policies_enabled
ON rate_limit_policies(enabled);

-- Index for route-based policy lookup
CREATE INDEX IF NOT EXISTS idx_rate_limit_policies_route
ON rate_limit_policies(route_pattern, http_method);