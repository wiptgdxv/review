# 评价/评论系统（Review Service）

> 基于 Go + Kratos 微服务框架实现的电商评价中台项目，包含 C 端、B 端、O 端及流式数据处理服务，采用 CQRS 架构模式，整合 MySQL、Redis、Kafka、Canal、Elasticsearch、Consul 等多种企业级中间件。

## 项目介绍

本项目是一个相对比较通用的微服务项目，在公司内部通常作为**中台服务**独立开发、独立部署，通过 RPC 方式与业务方对接。

评价/评论系统在不同业务形态下有广泛的应用场景：

- **电商类评价系统**：用户购买后收集评价，提升商家服务质量、辅助消费决策、增强平台口碑（淘宝、京东、抖音商城等）。
- **UGC 社区评论系统**：增加用户参与度和互动性，提升用户黏性和留存率（微博、B 站、小红书等）。

本项目站在开发者角度，从两类业务中总结共性，设计了一套具有普适性的技术方案，以实现一套**电商评价服务**为主。

## 系统架构

整个评价系统按数据流动方向，由 4 个微服务组成：

![电商评价系统架构](./docs/images/arch-ecom.png)

写路径走 MySQL，读路径走 Elasticsearch；中间通过 Canal 订阅 Binlog 投递到 Kafka，再由 `review-job`（课件中称作 `review-task`）异步写入 ES，构成典型的 **CQRS（命令查询职责分离）** 架构：

![CQRS 架构模式](./docs/images/arch-cqrs.png)

> CQRS：命令模型（写）走 MySQL 高效执行写入；查询模型（读）走 Redis + ES 支持各种读模式；两侧通过领域事件（Binlog → Kafka）异步同步，写读分离、各取所长。

### 模块划分

| 服务 | 角色 | 端口（HTTP/gRPC） | 功能 |
| --- | --- | --- | --- |
| **review-service** | 评价中台核心服务 | 8000 / 9000 | 评价的写入、查询、审核、回复、申诉等核心业务能力，对上游提供 gRPC 接口 |
| **review-b** | B 端（商家端） | 8001 / 9001 | 店铺评价列表、评价详情、回复评价、申诉评价 |
| **review-o** | O 端（运营端） | 8002 / 9002 | 评价审核、申诉审核、评价评级 |
| **review-job** | 流式数据同步服务 | 8004 / 9004 | 消费 Canal 投递到 Kafka 的 MySQL Binlog，将评价数据实时同步至 Elasticsearch |

> 说明：C 端入口在课程中称为 `review-c`，与 `review-b`/`review-o` 结构一致，可独立扩展。

## 技术栈

- **语言 / 框架**：Go 1.26 + [Kratos v2](https://go-kratos.dev/)
- **RPC / API**：gRPC + Protobuf + HTTP（kratos transport）
- **ORM**：[GORM](https://gorm.io/) + [GORM-Gen](https://gorm.io/gen/) 自动生成 DAL 代码
- **数据库**：MySQL 8.x（评价表 / 回复表 / 申诉表）
- **缓存**：Redis（C 端查询缓存 + `singleflight` 合并并发请求）
- **搜索引擎**：Elasticsearch 8.x（评价列表筛选、复杂查询）
- **消息队列**：Kafka（数据流转通道）
- **数据同步**：Canal 订阅 MySQL Binlog，写入 Kafka，实现 MySQL → ES 异构数据同步
- **服务注册与发现**：Consul（kratos registry/consul）
- **配置中心**：Kratos 配置组件 + YAML
- **参数校验**：`protoc-gen-validate`（在 proto 文件中声明校验规则）
- **依赖注入**：[Google Wire](https://github.com/google/wire)
- **分布式 ID**：[Snowflake 雪花算法](https://github.com/bwmarrin/snowflake)
- **可观测**：OpenTelemetry
- **容器化**：Dockerfile，可结合 docker-compose 一键起依赖

## 核心功能

### C 端（用户端）
- 发表评价（支持评分、文字、图片/视频、匿名等）
- 查看评价详情
- 查看自己的全部评价
- 按店铺/用户分页查询评价列表

### B 端（商家端）
- 店铺评价列表 / 评价详情
- 回复评价（含水平越权校验、GORM 事务保证一致性）
- 申诉评价（每条评价仅允许一次申诉，已存在则更新）

### O 端（运营端）
- 评价审核（待审核 / 审核通过 / 审核不通过 / 隐藏）
- 申诉审核
- 评价评级、运营备注

## 设计要点

- **CQRS 架构模式**：写操作走 MySQL（Command Model），读操作通过 ES（Query Model），由 `review-job` 通过 Canal + Kafka 异步同步数据，读写分离、各取所长。
- **雪花算法生成 ID**：评价、回复、申诉等全局唯一 ID 由本地 Snowflake 服务生成，避免依赖 DB 自增。
- **接口防水平越权**：例如商家回复评价时校验 `storeID` 是否匹配评价归属。
- **接口幂等**：通过订单 ID 唯一索引 + 业务层校验防止重复评价。
- **GORM 事务**：评价回复同时更新评价表的 `has_reply` 字段，使用事务保证一致性。
- **缓存设计**：
  - ES 查询优先使用 `filter`，命中查询缓存；
  - ES 前置 Redis 缓存，使用 `singleflight` 合并短时间内的并发请求，避免缓存击穿。
- **参数校验**：在 `.proto` 文件中通过 `validate.rules` 声明校验规则，注册 `validate.Validator()` 中间件统一拦截。
- **错误处理**：使用 kratos errors 组件生成业务错误码，通过 proto 文件定义、`make errors` 生成。
- **服务注册与发现**：`review-service` 启动时注册到 Consul，`review-b` / `review-o` 通过服务发现以 `discovery:///review.service` 调用。

## 数据库设计

主要表结构（详见 [`review-service/review.sql`](./review-service/review.sql)）：

| 表名 | 说明 |
| --- | --- |
| `review_info` | 评价主表（评分、商家服务评分、物流评分、内容、媒体、状态等） |
| `review_reply_info` | 商家回复表（关联 `review_id`，支持媒体） |
| `review_appeal_info` | 商家申诉表（每条评价唯一申诉，状态：待审核 / 通过 / 驳回） |

所有表均包含：`create_by` / `update_by` / `create_at` / `update_at` / `delete_at`（逻辑删除）/ `version`（乐观锁）等审计字段。

## 目录结构

```
review/
├── review-service/   # 评价中台核心服务（gRPC，对内）
│   ├── api/          # proto 文件（review / business / operation）
│   ├── cmd/          # 启动入口 + wire 依赖注入
│   ├── configs/      # config.yaml / registry.yaml
│   ├── internal/
│   │   ├── biz/      # 业务用例层（usecase）
│   │   ├── data/     # 数据访问层（GORM-Gen 生成的 query / model）
│   │   ├── server/   # gRPC / HTTP server 装配
│   │   ├── service/  # 服务层（proto Service 实现）
│   │   └── conf/     # 配置 pb
│   ├── pkg/          # snowflake 等公共组件
│   ├── review.sql    # 数据库初始化脚本
│   └── Dockerfile
├── review-b/         # B 端（商家端）BFF 服务
├── review-o/         # O 端（运营端）BFF 服务
└── review-job/       # 流式服务：Kafka → ES 同步
    └── internal/job/ # Jobworker：消费 Canal Binlog 写入 ES
```

## 快速开始

### 环境准备

```bash
# MySQL
docker run --name mysql -p 3306:3306 -e MYSQL_ROOT_PASSWORD=root1234 -d mysql

# Redis
docker run --name redis -p 6379:6379 -d redis:5.0.7

# Consul（服务注册中心）
docker run --name consul -p 8500:8500 -d consul

# Kafka / Elasticsearch / Canal 可参考 docker-compose 部署
```

### 初始化数据库

```bash
docker run -it --network host --rm mysql:latest \
  mysql --default-character-set=utf8mb4 -h127.0.0.1 -P3306 -uroot -p \
  < review-service/review.sql
```

### 启动服务

每个服务下都提供了 Makefile：

```bash
cd review-service

# 安装工具链
make init

# 生成 proto / 配置 / wire / openapi
make api
make config
make all

# 启动
go run ./cmd/review-service -conf ./configs
```

`review-b`、`review-o`、`review-job` 启动方式相同，注意修改各自 `configs/config.yaml` 中的 MySQL / Redis / Consul / Kafka / ES 地址。

### 容器化部署

```bash
cd review-service
docker build -t review-service:latest .
docker run --rm -p 8000:8000 -p 9000:9000 \
  -v $(pwd)/configs:/data/conf review-service:latest
```

## API 文档

Kratos 框架支持基于 proto 生成 OpenAPI 文档：

```bash
# 安装插件
go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest

# 生成 openapi.yaml
make api
```

将生成的 `openapi.yaml` 导入 [Swagger Editor](https://editor.swagger.io/) 即可在线浏览 / 调试。

主要 HTTP 路由示例：

| Method | Path | 说明 |
| --- | --- | --- |
| POST | `/v1/review` | 创建评价（C 端） |
| GET | `/v1/review/{reviewID}` | 查看评价详情 |
| GET | `/v1/{userID}/reviews` | 用户的全部评价 |
| GET | `/v1/reviews/store/{storeID}` | 店铺评价列表 |
| POST | `/b/v1/review/reply` | 商家回复评价（B 端） |
| POST | `/b/v1/review/appeal` | 商家申诉评价（B 端） |
| POST | `/o/v1/review/audit` | 运营审核评价（O 端） |
| POST | `/o/v1/appeal/audit` | 运营审核申诉（O 端） |

## 项目收益

- 了解大型中台项目的架构设计与演进思路；
- 掌握 CQRS 架构模式在真实业务中的落地方式；
- 熟悉 Kratos 微服务框架及其组件（middleware、registry、transport、errors 等）；
- 锻炼使用 Canal、Kafka、Elasticsearch、Redis 等中间件解决业务问题的能力；
- 沉淀微服务参数校验、错误处理、事务、防越权、缓存等通用最佳实践。

## 扩展阅读

- 产品设计：[如何设计电商评价系统](https://zhuanlan.zhihu.com/p/64064553)、[Designing Better Online Review Systems](https://www.nngroup.com/articles/review-system-design/)
- 技术架构：[百度评论中台的设计与探索](https://mp.weixin.qq.com/s/3PiVoSroFOzMr_qV-pkVqg)、[B 站评论系统架构设计](https://mp.weixin.qq.com/s/I-_pjUWyq6zV_DhKChCLhA)
- 缓存模式：[缓存更新的套路 - 酷壳](https://coolshell.cn/articles/17416.html)
- 书籍推荐：《微服务架构设计模式》

## License

本项目仅用于学习与交流，各子服务采用 MIT License，详见各服务目录下的 [`LICENSE`](./review-service/LICENSE) 文件。
