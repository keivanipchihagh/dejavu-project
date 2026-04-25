# dejavu-project

[CI](https://github.com/keivanipchihagh/dejavu-project/actions/workflows/ci.yaml)

## Table of Content

- [Architecture](#architecture)
- [License](#license)

## Architecture

### Signal Alerting

An **alert** is a strategy applied to a market (`broker + symbol + interval`). When the market produces a new candle at the alert's interval boundary, the strategy is evaluated and signal is produced.

**Alert Trigger**

We ingest raw `1m` candles and publish them to a Redis Stream. A consumer listens to this stream and checks each incoming candle against a modulo on its timestamp to determine whether it satisfies the alert's trigger condition. Only candles that land on a boundary trigger evaluation — all others are discarded immediately. This means a `1d` alert fires exactly once per day regardless of the 1440 candles that pass through the stream.

**Caching Mechanism**

At each interval boundary, all alerts sharing the same `(broker, symbol, interval)` are triggered simultaneously. To minimize redundant database queries, the required candlestick window is cached in Redis for some time after the first alert fires. Subsequent alerts for the same market and interval reuse this cached data. This approach reduces DB queries at each boundary from `O(alerts)` to `O(unique markets)`, without any additional grouping logic. The only tradeoff is that the system must fetch enough candlesticks to satisfy the largest lookback period across all alerts in the group.
