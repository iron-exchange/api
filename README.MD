# API 服务 (API Service)

> 企业级交易所 API 服务 - 提供订单、交易、行情等核心接口

## 项目概述

本项目是基于 GoFrame v2 开发的**交易所 API 服务**,提供完整的交易、订单、行情、资产管理等 RESTful API 接口。

### 核心特性

- ✅ **订单管理**: 下单、撤单、查询订单
- ✅ **交易系统**: 实时撮合、成交推送
- ✅ **行情服务**: K线、深度、Ticker
- ✅ **资产管理**: 充值、提现、余额查询
- ✅ **用户系统**: 注册、登录、KYC
- ✅ **Kafka 集成**: 异步事件处理
- 🚧 **WebSocket**: 实时推送 (规划中)

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Go 1.21+ |
| 框架 | GoFrame v2 |
| 数据库 | PostgreSQL / MySQL |
| 缓存 | Redis |
| 消息队列 | Kafka (segmentio/kafka-go) |
| API 文档 | Swagger/OpenAPI |

## 项目结构

```
api/
├── api/                    # Proto 定义和生成代码
├── internal/
│   ├── cmd/               # 启动入口
│   ├── controller/        # HTTP 控制器
│   ├── logic/             # 业务逻辑
│   ├── model/             # 数据模型
│   ├── dao/               # 数据访问层
│   └── service/           # 服务层
├── manifest/              # 配置清单
│   └── config/
│       └── config.yaml    # 主配置
├── proto/                 # Protobuf 定义
├── hack/                  # 工具脚本
└── utility/               # 工具函数
```

## 功能模块进度

### ✅ 已完成

#### Phase 1: 基础框架
- [x] 项目初始化
- [x] GoFrame 框架集成
- [x] 配置管理
- [x] 日志系统
- [x] 数据库连接

#### Phase 2: 用户系统
- [x] 用户注册
- [x] 用户登录
- [x] JWT 认证
- [x] 权限管理
- [ ] KYC 认证

#### Phase 3: 订单系统
- [x] 限价单
- [x] 市价单
- [x] 订单查询
- [x] 订单撤销
- [ ] 止损止盈单
- [ ] 条件单

#### Phase 4: 交易系统
- [x] 撮合引擎对接
- [x] 成交记录
- [x] 交易历史查询
- [ ] 交易手续费计算
- [ ] 返佣系统

#### Phase 5: 行情服务
- [x] 实时 Ticker
- [x] 深度数据
- [x] K线数据
- [ ] 24h 统计
- [ ] 交易对列表

#### Phase 6: 资产管理
- [x] 余额查询
- [x] 资产流水
- [ ] 充值接口
- [ ] 提现接口
- [ ] 内部转账

#### Phase 7: Kafka 集成
- [x] Producer 封装
- [x] Consumer 封装
- [x] 订单事件发布
- [x] 交易事件发布
- [x] 余额事件发布
- [ ] 行情事件发布

### 🚧 进行中

#### Phase 8: WebSocket 推送
- [ ] **基础框架**
  - [ ] WebSocket 连接管理
  - [ ] 心跳机制
  - [ ] 断线重连
  - [ ] 订阅管理

- [ ] **私有推送**
  - [ ] 订单更新推送
  - [ ] 成交推送
  - [ ] 余额变更推送
  - [ ] 持仓变更推送

- [ ] **公共推送**
  - [ ] Ticker 推送
  - [ ] 深度推送
  - [ ] K线推送
  - [ ] 成交流推送

#### Phase 9: API 优化
- [ ] **性能优化**
  - [ ] Redis 缓存
  - [ ] 查询优化
  - [ ] 连接池优化
  - [ ] 限流控制

- [ ] **安全加固**
  - [ ] API 签名验证
  - [ ] IP 白名单
  - [ ] 防重放攻击
  - [ ] 敏感数据加密

- [ ] **监控告警**
  - [ ] Prometheus 指标
  - [ ] 链路追踪
  - [ ] 错误告警
  - [ ] 性能监控

### 📋 待规划

#### Phase 10: 高级功能
- [ ] 合约交易
- [ ] 杠杆交易
- [ ] 理财产品
- [ ] 质押挖矿
- [ ] NFT 市场

#### Phase 11: 运营工具
- [ ] 管理后台
- [ ] 数据报表
- [ ] 风控系统
- [ ] 客服系统

## API 接口列表

### 用户接口
- `POST /api/v1/user/register` - 用户注册
- `POST /api/v1/user/login` - 用户登录
- `GET /api/v1/user/info` - 获取用户信息
- `PUT /api/v1/user/profile` - 更新用户资料

### 订单接口
- `POST /api/v1/order/create` - 创建订单
- `DELETE /api/v1/order/:id` - 撤销订单
- `GET /api/v1/order/:id` - 查询订单详情
- `GET /api/v1/orders` - 查询订单列表
- `GET /api/v1/orders/open` - 查询当前委托

### 交易接口
- `GET /api/v1/trades` - 查询成交记录
- `GET /api/v1/trades/history` - 查询历史成交

### 行情接口
- `GET /api/v1/market/ticker` - 获取 Ticker
- `GET /api/v1/market/depth` - 获取深度
- `GET /api/v1/market/kline` - 获取 K线
- `GET /api/v1/market/trades` - 获取成交流

### 资产接口
- `GET /api/v1/asset/balance` - 查询余额
- `GET /api/v1/asset/history` - 查询资产流水
- `POST /api/v1/asset/deposit` - 充值申请
- `POST /api/v1/asset/withdraw` - 提现申请

## Kafka 主题

| Topic | 描述 | 生产者 | 消费者 |
|-------|------|--------|--------|
| `order.events` | 订单事件 | API | WS/Audit |
| `trade.events` | 成交事件 | Matching | API/WS |
| `balance.events` | 余额变更 | API | WS/Risk |
| `market.ticker` | Ticker 行情 | Matching | WS |
| `market.depth` | 深度行情 | Matching | WS |

详见: [Kafka 使用说明](./README.kafka.md)

## 快速开始

### 安装依赖

```bash
go mod download
```

### 配置

修改配置文件:
```yaml
# manifest/config/config.yaml
server:
  address: ":8080"
  
database:
  default:
    - link: "mysql:root:password@tcp(127.0.0.1:3306)/exchange"

redis:
  default:
    address: "127.0.0.1:6379"

kafka:
  brokers: ["localhost:9092"]
  clientID: "exchange-api"
```

### 启动服务

```bash
# 开发环境
go run main.go

# 生产环境
make build
./bin/api
```

### API 文档

访问 Swagger 文档:
```
http://localhost:8080/swagger
```

## 测试

```bash
# 单元测试
go test ./internal/...

# 集成测试
go test -tags=integration ./test/...

# 覆盖率
go test -cover ./internal/...
```

## 部署

### Docker 部署

```bash
# 构建镜像
docker build -t api-service:latest .

# 启动服务
docker-compose up -d
```

### K8s 部署

```bash
kubectl apply -f deploy/k8s/
```

## 监控

### Prometheus 指标

访问 `http://localhost:8080/metrics` 查看指标:

- `api_requests_total` - API 请求总数
- `api_request_duration_seconds` - API 请求耗时
- `order_created_total` - 订单创建总数
- `trade_executed_total` - 成交总数

## 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/xxx`)
3. 提交代码 (`git commit -m 'Add xxx'`)
4. 推送到分支 (`git push origin feature/xxx`)
5. 创建 Pull Request

## 许可证

MIT License

---

**最后更新**: 2026-02-11