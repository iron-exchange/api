# Kafka usage (segmentio/kafka-go)

## Config
See `manifest/config/config.yaml`:
```yaml
kafka:
  brokers: ["kafka-1:9092", "kafka-2:9092"]
  clientID: "exchange-api"
  topics:
    orderEvents: "order.events"
    tradeEvents: "trade.events"
    balanceEvents: "balance.events"
  consumer:
    groupID: "exchange-api-group"
    minBytes: 1
    maxBytes: 1048576
    commitInterval: "1s"
  producer:
    batchSize: 100
    batchTimeout: "100ms"
```

## Producer example
```go
ctx := gctx.New()
p := kafka.NewProducer(kafka.LoadProducerConfig(ctx, "orderEvents"))
defer p.Close()
_ = p.Produce(ctx, []byte("order-123"), []byte(`{"status":"filled"}`))
```

## Consumer example
```go
ctx, cancel := context.WithCancel(gctx.New())
c := kafka.NewConsumer(kafka.LoadConsumerConfig(ctx, "orderEvents"))
wait := kafka.RunConsumer(ctx, c, func(ctx context.Context, m kafka.Message) error {
    // handle message
    return nil
})
// cancel when done
cancel()
_ = wait()
```

## Topic hints (WS dispatcher will consume)
- `order.events`: 下单、撤单事件，供异步处理/审计/私有推送。
- `trade.events`: 成交事件，供清结算/私有推送。
- `balance.events`: 余额变更，供风控/通知/私有推送。
- `market.ticker`: 行情 ticker，供公共推送。
- `market.depth`: 行情深度，供公共推送。
