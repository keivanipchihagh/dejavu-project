# Hermes
Messenger of the gods, god of travelers, trade, and data-like movement.

## System Architecture Strategy
Event-Driven Streaming Architecture with real-time aggregation and persistent storage. The system should handle:
- Real-time `1m` kline ingestion from multiple exchanges
- Live aggregation to multiple timeframes (`5m`, `15m`, `1h`, `4h`, `1d`)
- Historical data backfill and gap detection
- Low-latency access for trading algorithms

### 1. Data Ingestion Layer
This step involves ingesting raw `1m` kline ticks using websockets and publishing candlestick data into Kafka stream.

Key Considerations:
- Multiple clients per exchange (Binance, Coinbase, etc.)
- Connection pooling and automatic reconnection
- Rate limiting and backpressure handling
- Publish raw `1m` klines to Kafka topics (partitioned by symbol)

### 2. Stream Processing Layer
This step involves consuming `1m` klines from Kafka, applying windowed aggregations (tumbling windows) and publishing it into downstream topics.
Real-time Aggregation Pipeline:

Key Considerations:
- **Watermarking**: Handle late-arriving data and out-of-order events (allow 2-3 second grace period)
- **Ordering**: Ensure that events are processed in the correct order

### 3. Storage Architecture

#### Hot Path (Real-time):
```
Kafka Streams/Sorted Sets
├── latest_klines:{symbol}:{timeframe} (last 1000 candles)
├── price_cache:{symbol} (current price, volume)
└── market_summary (24h stats, rankings)
```

#### Warm Path (Recent Historical):
```
TimescaleDB
├── Partitioned by (exchange, symbol, date)
├── Materialized views for common aggregations
├── TTL policies (keep 1s data for 30 days, 1m for 2 years)
└── Compression and indexing
```

#### Cold Path (Long-term Storage):
```
MinIO (Parquet format)
├── Partitioned by year/month/day
├── Compressed and columnar
└── Lifecycle policies
```