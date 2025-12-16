CREATE DATABASE IF NOT EXISTS pizzeria_logs;
DROP TABLE IF EXISTS pizzeria_logs.logs;

CREATE TABLE IF NOT EXISTS pizzeria_logs.logs
(
    timestamp String,
    timestamp_dt DateTime64(3) MATERIALIZED parseDateTime64BestEffort(timestamp),
    log_level String,
    log_message String,
    caller String,
    service String,
    environment String,
    added_by_logstash String,
    processed_at String,
    id UInt32 DEFAULT 0,
    name String DEFAULT '',
    price Float64 DEFAULT 0,
    method String DEFAULT '',
    host_name String DEFAULT '',
    log_file_path String DEFAULT '',
    log_offset UInt64 DEFAULT 0,
    INDEX idx_timestamp_dt timestamp_dt TYPE minmax GRANULARITY 3,
    INDEX idx_level log_level TYPE set(100) GRANULARITY 4
)
ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp_dt)
ORDER BY (timestamp_dt, log_level)
TTL timestamp_dt + INTERVAL 30 DAY;

DROP TABLE IF EXISTS pizzeria_logs.logs_stats;

CREATE MATERIALIZED VIEW IF NOT EXISTS pizzeria_logs.logs_stats
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMMDD(timestamp_dt)
ORDER BY (timestamp_dt, log_level, service)
AS SELECT
    toStartOfMinute(timestamp_dt) AS timestamp_dt,
    log_level,
    service,
    count() AS count
FROM pizzeria_logs.logs
GROUP BY timestamp_dt, log_level, service;
