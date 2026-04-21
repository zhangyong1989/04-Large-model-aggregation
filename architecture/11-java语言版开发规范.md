# Java 语言版开发规范（AI 网关场景）

> 适用范围：大模型聚合网关、路由引擎、Provider 适配层、流式转发链路。  
> 规范级别：`MUST`（必须）、`SHOULD`（建议）、`MAY`（可选）。

## 1. 目标与原则

1. `MUST` 保证流式请求低延迟、可中断、可观测。
2. `MUST` 保证高并发下线程、连接与内存稳定。
3. `MUST` 保证错误可归因、可追踪、可降级。
4. `SHOULD` 在全链路复用统一 DTO、错误码与中间件策略。

## 2. 并发模型与线程治理

### 2.1 响应式优先（WebFlux）

1. `MUST` 网关流式链路基于 WebFlux + Reactor，禁止阻塞式 I/O 进入事件循环线程。
2. `MUST` Provider 调用链保持非阻塞（`WebClient` / 异步客户端）。
3. `MUST` 明确区分 CPU 密集与 I/O 密集任务，避免在同一调度器混跑。

### 2.2 Java 21 特性使用

1. `MAY` 在非 Reactor 主链路的并发任务中使用 Virtual Threads（如离线任务、后台聚合）。
2. `SHOULD` 使用 Structured Concurrency 管理并发探测/并发降级任务。
3. `MUST` 禁止无边界线程创建，统一由框架或受控执行器管理。

## 3. 上下文、超时与取消传播

1. `MUST` 入口请求设置总超时，下游调用设置更短子超时（分层超时）。
2. `MUST` 客户端断开时取消上游 Provider 请求，避免算力空转。
3. `MUST` 流式场景设置“单 chunk 最大静默时间”，超时触发 fallback。
4. `SHOULD` 在 trace/span 中记录 timeout 与 cancel 原因。

## 4. HTTP 客户端与连接池

1. `MUST` 复用 `WebClient` / 连接池，禁止每次请求新建客户端实例。
2. `MUST` 显式配置连接池与网络参数：
   - connect timeout
   - read/write timeout
   - max connections
   - pending acquire timeout
3. `SHOULD` 按 Provider 维度隔离客户端配置（便于限流、熔断与观测）。

## 5. 流式传输规范（SSE）

1. `MUST` 透明转发 SSE，禁止对完整流进行全量缓存后返回。
2. `MUST` 以增量方式输出 chunk，保障 TTFT 与连续体验。
3. `MUST` 正确处理 `[DONE]`、上游中断、下游断连三类结束路径。
4. `MUST` 流式过程中实时累计 token 与成本，不能仅在结束后统计。
5. `SHOULD` 统一 chunk 结构，适配层仅做协议映射。

## 6. 流量治理（限流 / 熔断 / 降级）

1. `MUST` 限流维度至少包含：租户、API Key、模型、Provider。
2. `MUST` 同时支持 TPM（Token/Minute）与 RPM（Request/Minute）。
3. `MUST` 对 429/5xx/超时实施熔断与降级（含冷却与恢复）。
4. `MUST` fallback 仅用于可恢复错误；内容安全拒绝类错误禁止 fallback。
5. `SHOULD` 熔断状态机至少包含：`HEALTHY`、`DEGRADED`、`UNHEALTHY`。

## 7. 内存与序列化规范

1. `MUST` 禁止在热路径拼接超大字符串，优先流式处理与按需解析。
2. `SHOULD` 控制 Jackson 最大内存占用（如 codec `maxInMemorySize`）。
3. `MUST` 对大对象请求设置体积上限，超过阈值拒绝或旁路。
4. `SHOULD` 减少对象复制与中间态集合，避免频繁 GC 抖动。

## 8. 多模态与大包请求处理

1. `MUST` 对图片/视频采用“元数据解析 + 二进制旁路”策略。
2. `MUST` 设置请求体大小限制、MIME 白名单、文件类型校验。
3. `MUST` 临时对象（文件、URL）必须设置 TTL 与异步清理。
4. `SHOULD` 优先传引用（URL/对象存储键），避免 Base64 全量透传。

## 9. 错误处理与重试

1. `MUST` 建立统一错误码映射（Provider 私有错误 -> 平台标准错误）。
2. `MUST` 重试仅用于幂等且可恢复错误（网络抖动、部分 5xx）。
3. `MUST` 配置最大重试次数与退避策略（指数退避 + 抖动）。
4. `MUST` 日志保留 `trace_id`、tenant、provider、model、status_code、error_type。

## 10. 可观测性规范

1. `MUST` 指标最少覆盖：
   - 请求量（QPS/RPM/TPM）
   - 成功率与错误率
   - TTFT、总延迟、P95/P99
   - fallback 率、熔断状态
   - token 与成本
2. `MUST` 接入 Micrometer + OpenTelemetry，全链路透传 TraceID。
3. `SHOULD` 关键租户支持按租户维度指标看板与告警。

## 11. 安全与合规

1. `MUST` API Key 仅存哈希，日志中仅展示前缀或脱敏值。
2. `MUST` 请求参数做 schema 校验与风险字段校验。
3. `MUST` 支持区域/供应商合规约束（如“数据不出境”路由过滤）。
4. `MUST` 禁止日志打印完整 prompt、密钥、个人敏感数据。

## 12. 代码组织与接口约定

1. `MUST` Provider 实现统一接口（chat、stream、health、countTokens）。
2. `MUST` 路由职责拆分为：解析、筛选、排序、负载均衡、fallback。
3. `SHOULD` 分层结构：`controller/filter -> service -> router/provider -> mapper/repo`。
4. `MUST` 统一异常处理器与统一响应结构，避免分散定义。

## 13. 测试与发布门禁

1. `MUST` 单测覆盖：路由策略、错误映射、限流与熔断状态机。
2. `MUST` 集成测试覆盖：流式输出、fallback、预算校验、计费统计。
3. `SHOULD` 压测关注：TTFT、P99、GC、连接池饱和度、队列等待时间。
4. `MUST` 发布前执行：
   - `gradle test --no-daemon`
   - `gradle :gateway-core:bootJar --no-daemon -x test`

## 14. AI 可执行检查清单（用于 Code Review）

- [ ] 流式链路未引入阻塞调用
- [ ] context/超时/取消传播完整
- [ ] WebClient 与连接池为复用实例
- [ ] SSE 为增量透传，无全量缓存
- [ ] 限流覆盖 TPM + RPM，且租户/API Key/模型维度生效
- [ ] fallback 仅用于可恢复错误
- [ ] 大包请求有限制与旁路策略
- [ ] 指标与 trace 字段完整（含 trace_id）
- [ ] 错误码映射统一，日志不泄露敏感信息
- [ ] 测试与构建命令可通过
