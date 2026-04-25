# Architecture: Signal Alerting

> Read this when working on alerts, the athena pipeline, Redis streams, or candlestick ingestion.

## What is an Alert

An **alert** is a strategy applied to a market (`broker + symbol + interval`). When the market produces a new candle at the alert's interval boundary, the strategy is evaluated and a signal is produced.

## Alert Trigger

Raw `1m` candles are ingested and published to a Redis Stream. A consumer checks each incoming candle against a modulo on its timestamp to determine whether it satisfies the alert's trigger condition. Only candles that land on a boundary trigger evaluation — all others are discarded immediately. A `1d` alert fires exactly once per day regardless of the 1440 candles that pass through the stream.

## Caching Mechanism

At each interval boundary, all alerts sharing the same `(broker, symbol, interval)` are triggered simultaneously. The required candlestick window is cached in Redis after the first alert fires — subsequent alerts for the same market reuse it. This reduces DB queries at each boundary from `O(alerts)` to `O(unique markets)` with no grouping logic. Tradeoff: the system must fetch enough candlesticks to satisfy the largest lookback period across all alerts in the group.
