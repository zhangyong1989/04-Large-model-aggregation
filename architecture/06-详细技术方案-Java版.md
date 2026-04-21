# 大模型聚合服务 — 详细技术方案 (Java)

## 一、技术选型总览

### 1.1 核心技术栈

| 层级             | 技术选型                              | 版本       | 选型理由                                             |
| ---------------- | ------------------------------------- | ---------- | ---------------------------------------------------- |
| **开发语言**     | Java                                  | 21 (LTS)   | 虚拟线程 (Virtual Threads)、ZGC 低延迟 GC、生态成熟   |
| **框架**         | Spring Boot                           | 3.3+       | 企业级首选、WebFlux 响应式支持、生态完整               |
| **响应式**       | Spring WebFlux + Reactor              | —          | 非阻塞流式 SSE 处理、背压控制                          |
| **ORM**          | MyBatis-Plus                          | 3.5+       | 灵活 SQL 控制、代码生成、国内团队友好                  |
| **连接池**       | HikariCP                              | 5.x        | Spring Boot 默认、性能最优                            |
| **缓存**         | Redisson                              | 3.30+      | 分布式锁、限流器、布隆过滤器开箱即用                   |
| **消息队列**     | Spring Kafka                          | —          | 异步日志/计费事件投递                                  |
| **HTTP 客户端**  | JDK HttpClient + WebClient            | —          | 原生异步、SSE 流式读取、虚拟线程友好                   |
| **链路追踪**     | Micrometer + OpenTelemetry            | —          | Spring 官方集成、标准化 Tracing/Metrics                |
| **API 文档**     | SpringDoc OpenAPI (Swagger)           | 2.x        | 注解自动生成 OpenAPI 3.0                              |
| **校验**         | Jakarta Validation (Hibernate)        | —          | 声明式参数校验                                        |
| **JSON**         | Jackson                               | —          | Spring 默认、流式解析支持                              |
| **构建工具**     | Gradle (Kotlin DSL)                   | 8.x        | 增量编译快、多模块管理好                               |
| **测试**         | JUnit 5 + Mockito + Testcontainers   | —          | 单测 + 集成测试 (真实容器)                             |
| **容器化**       | Docker + Docker Compose               | —          | 本地开发 + CI/CD                                      |
| **编排部署**     | Kubernetes + Helm                     | —          | 生产级弹性伸缩                                        |

### 1.2 基础设施组件

| 组件           | 选型                    | 用途                                 |
| -------------- | ----------------------- | ------------------------------------ |
| 关系数据库     | PostgreSQL 16           | 租户/密钥/模型配置/账单              |
| 时序分析库     | TimescaleDB (PG 扩展)    | 请求日志、Token 用量、性能分析（复用已有 PG）|
| 缓存 & 限流   | Redis 7 Cluster          | 限流计数器、语义缓存、预算跟踪       |
| 消息队列       | Kafka 3.x               | 日志异步写入、计费事件               |
| 对象存储       | MinIO / S3              | 多模态文件中转                       |
| 向量数据库     | PostgreSQL + pgvector  | 语义缓存 Embedding 检索（复用已有 PG） |
| 配置中心       | Nacos 2.x               | 动态配置热更新                       |
| 监控           | Prometheus + Grafana    | 指标采集 + 可视化                    |
| 链路追踪       | Jaeger                  | 分布式链路追踪                       |
| 网关/LB        | Nginx / Traefik         | 入口负载均衡 + TLS 终止              |

### 1.3 Java 21 关键特性利用

| 特性                     | 在本项目中的应用                                                    |
| ------------------------ | ------------------------------------------------------------------- |
| **Virtual Threads**      | 每个请求分配虚拟线程，高并发下不再受限于线程池大小                    |
| **Structured Concurrency** | Fallback 链并发探测、多供应商并行健康检查                           |
| **Record**               | 不可变数据结构 (DTO/VO)，简化模型定义                               |
| **Sealed Interface**     | Provider 接口、路由策略的类型安全限定                                |
| **Pattern Matching**     | 请求/响应转换时的类型匹配                                           |
| **Text Blocks**          | SQL 语句、JSON 模板的可读性                                         |
| **ZGC**                  | 亚毫秒级 GC 暂停，保障流式响应低延迟                                |

---

## 二、项目工程结构 (多模块 Gradle)

```
llm-gateway/
├── settings.gradle.kts                     # 多模块配置
├── build.gradle.kts                        # 根构建脚本
├── gradle.properties
│
├── gateway-api/                            # API 定义 (接口 + DTO)
│   └── src/main/java/com/llm/gateway/api/
│       ├── dto/                            # 请求/响应 DTO
│       │   ├── ChatRequest.java
│       │   ├── ChatResponse.java
│       │   ├── ChatChunk.java
│       │   ├── Message.java
│       │   ├── Usage.java
│       │   └── ErrorResponse.java
│       ├── enums/                          # 枚举定义
│       │   ├── ProviderType.java
│       │   ├── ModelCategory.java
│       │   ├── RouteStrategy.java
│       │   └── HealthStatus.java
│       └── constants/                      # 常量
│           └── HeaderConstants.java
│
├── gateway-core/                           # 核心业务 (主模块)
│   └── src/main/java/com/llm/gateway/
│       ├── GatewayApplication.java         # Spring Boot 启动类
│       │
│       ├── config/                         # 配置类
│       │   ├── AppProperties.java          # 主配置绑定
│       │   ├── RedisConfig.java
│       │   ├── WebFluxConfig.java
│       │   ├── KafkaConfig.java
│       │   ├── HttpClientConfig.java
│       │   └── OpenApiConfig.java
│       │
│       ├── controller/                     # Controller (WebFlux)
│       │   ├── ChatController.java         # /v1/chat/completions
│       │   ├── ModelController.java        # /v1/models
│       │   ├── EmbeddingController.java    # /v1/embeddings
│       │   └── HealthController.java       # /healthz, /readyz
│       │
│       ├── filter/                         # WebFilter (中间件)
│       │   ├── AuthFilter.java             # API Key 认证
│       │   ├── RateLimitFilter.java        # 多维度限流
│       │   ├── TraceFilter.java            # 链路追踪
│       │   ├── LoggingFilter.java          # 请求日志
│       │   └── CorsFilter.java            # 跨域
│       │
│       ├── service/                        # 业务逻辑层
│       │   ├── ChatService.java            # 对话编排 (核心)
│       │   ├── AuthService.java            # 认证鉴权
│       │   ├── BudgetService.java          # 预算管控
│       │   ├── BillingService.java         # 计费逻辑
│       │   ├── CacheService.java           # 语义缓存
│       │   └── ModelService.java           # 模型管理
│       │
│       ├── router/                         # 智能路由引擎
│       │   ├── RouteEngine.java            # 路由主引擎
│       │   ├── ModelResolver.java          # 模型解析 (别名/分组)
│       │   ├── CapabilityFilter.java       # 能力筛选
│       │   ├── AvailabilityFilter.java     # 可用性过滤
│       │   ├── strategy/                   # 路由策略
│       │   │   ├── RouteStrategy.java      # 策略接口
│       │   │   ├── CostStrategy.java
│       │   │   ├── LatencyStrategy.java
│       │   │   ├── QualityStrategy.java
│       │   │   └── BalancedStrategy.java
│       │   ├── LoadBalancer.java           # 加权轮询
│       │   ├── FallbackManager.java        # Fallback 链管理
│       │   └── HealthChecker.java          # 供应商健康检查
│       │
│       ├── provider/                       # 供应商适配层
│       │   ├── LLMProvider.java            # Provider 统一接口
│       │   ├── ProviderRegistry.java       # Provider 注册中心
│       │   ├── AbstractProvider.java       # 抽象基类
│       │   ├── openai/                     # OpenAI 适配
│       │   │   ├── OpenAIProvider.java
│       │   │   ├── OpenAITransformer.java
│       │   │   └── OpenAIStreamReader.java
│       │   ├── anthropic/                  # Anthropic Claude 适配
│       │   │   ├── AnthropicProvider.java
│       │   │   ├── AnthropicTransformer.java
│       │   │   ├── AnthropicStreamReader.java
│       │   │   └── dto/                    # Anthropic 私有 DTO
│       │   │       ├── AnthropicRequest.java
│       │   │       └── AnthropicResponse.java
│       │   ├── google/                     # Google Gemini
│       │   │   ├── GeminiProvider.java
│       │   │   └── GeminiTransformer.java
│       │   ├── qwen/                       # 通义千问
│       │   │   └── QwenProvider.java       # OpenAI 兼容, 继承基类
│       │   ├── deepseek/                   # DeepSeek
│       │   │   └── DeepSeekProvider.java
│       │   ├── moonshot/                   # Moonshot (Kimi)
│       │   │   └── MoonshotProvider.java
│       │   └── ollama/                     # 本地模型
│       │       └── OllamaProvider.java
│       │
│       ├── stream/                         # 流式处理
│       │   ├── SseEmitterManager.java      # SSE 发射管理
│       │   ├── SseStreamReader.java        # 上游 SSE 解析
│       │   ├── StreamTokenCounter.java     # 流式 Token 实时计数
│       │   └── BackpressureHandler.java    # 背压控制
│       │
│       ├── entity/                         # 数据库实体 (DO)
│       │   ├── TenantEntity.java
│       │   ├── ApiKeyEntity.java
│       │   ├── ProviderEntity.java
│       │   ├── ModelEntity.java
│       │   ├── ModelAliasEntity.java
│       │   ├── FallbackChainEntity.java
│       │   └── BillingMonthlyEntity.java
│       │
│       ├── mapper/                         # MyBatis-Plus Mapper
│       │   ├── TenantMapper.java
│       │   ├── ApiKeyMapper.java
│       │   ├── ProviderMapper.java
│       │   ├── ModelMapper.java
│       │   └── BillingMapper.java
│       │
│       ├── event/                          # 事件 & 消息
│       │   ├── RequestLogEvent.java
│       │   ├── BillingEvent.java
│       │   └── KafkaEventPublisher.java
│       │
│       └── exception/                      # 异常处理
│           ├── BizException.java           # 业务异常
│           ├── ErrorCode.java              # 统一错误码
│           └── GlobalExceptionHandler.java # 全局异常处理器
│
├── gateway-admin/                          # 管理后台服务 (可选独立部署)
│   └── src/main/java/com/llm/gateway/admin/
│       ├── AdminApplication.java
│       ├── controller/
│       │   ├── TenantAdminController.java
│       │   ├── ProviderAdminController.java
│       │   ├── ModelAdminController.java
│       │   └── BillingAdminController.java
│       └── service/
│           └── ...
│
├── gateway-billing/                        # 计费消费者服务
│   └── src/main/java/com/llm/gateway/billing/
│       ├── BillingApplication.java
│       ├── consumer/
│       │   ├── RequestLogConsumer.java     # Kafka → TimescaleDB
│       │   └── BillingEventConsumer.java   # Kafka → PostgreSQL 汇总
│       └── service/
│           └── BillingAggregator.java
│
├── migrations/                             # Flyway 数据库迁移
│   ├── V1__init_tenant.sql
│   ├── V2__init_provider.sql
│   ├── V3__init_model.sql
│   ├── V4__init_apikey.sql
│   └── V5__init_billing.sql
│
├── deploy/                                 # 部署配置
│   ├── docker/
│   │   ├── Dockerfile
│   │   └── Dockerfile.dev
│   ├── docker-compose.yml
│   ├── k8s/
│   │   ├── gateway-deployment.yaml
│   │   ├── gateway-service.yaml
│   │   └── gateway-hpa.yaml
│   └── helm/
│       └── llm-gateway/
│
├── config/                                 # 配置文件
│   ├── application.yml
│   ├── application-dev.yml
│   ├── application-prod.yml
│   └── providers.yml
│
└── docs/                                   # 项目文档
    └── api/
        └── openapi.yaml
```

---

## 三、Gradle 构建配置

### 3.1 根 `build.gradle.kts`

```kotlin
plugins {
    java
    id("org.springframework.boot") version "3.3.0" apply false
    id("io.spring.dependency-management") version "1.1.5" apply false
}

allprojects {
    group = "com.llm.gateway"
    version = "1.0.0-SNAPSHOT"

    repositories {
        mavenCentral()
    }
}

subprojects {
    apply(plugin = "java")
    apply(plugin = "org.springframework.boot")
    apply(plugin = "io.spring.dependency-management")

    java {
        toolchain {
            languageVersion.set(JavaLanguageVersion.of(21))
        }
    }

    dependencies {
        // Spring Boot 基础
        implementation("org.springframework.boot:spring-boot-starter-webflux")
        implementation("org.springframework.boot:spring-boot-starter-validation")
        implementation("org.springframework.boot:spring-boot-starter-actuator")

        // Lombok
        compileOnly("org.projectlombok:lombok")
        annotationProcessor("org.projectlombok:lombok")

        // 测试
        testImplementation("org.springframework.boot:spring-boot-starter-test")
        testImplementation("io.projectreactor:reactor-test")
        testImplementation("org.testcontainers:testcontainers:1.19.8")
        testImplementation("org.testcontainers:junit-jupiter:1.19.8")
        testImplementation("org.testcontainers:postgresql:1.19.8")
    }

    tasks.withType<Test> {
        useJUnitPlatform()
        jvmArgs("--enable-preview")
    }

    tasks.withType<JavaCompile> {
        options.compilerArgs.add("--enable-preview")
    }
}
```

### 3.2 `gateway-core/build.gradle.kts`

```kotlin
dependencies {
    implementation(project(":gateway-api"))

    // 数据库
    implementation("com.baomidou:mybatis-plus-spring-boot3-starter:3.5.6")
    implementation("org.postgresql:postgresql")
    implementation("org.flywaydb:flyway-core")
    implementation("org.flywaydb:flyway-database-postgresql")

    // Redis
    implementation("org.redisson:redisson-spring-boot-starter:3.30.0")

    // Kafka
    implementation("org.springframework.kafka:spring-kafka")

    // 链路追踪 & 监控
    implementation("io.micrometer:micrometer-tracing-bridge-otel")
    implementation("io.opentelemetry:opentelemetry-exporter-otlp")
    runtimeOnly("io.micrometer:micrometer-registry-prometheus")

    // API 文档
    implementation("org.springdoc:springdoc-openapi-starter-webflux-ui:2.5.0")

    // 工具
    implementation("com.knuddels:jtokkit:1.0.0")   // Token 计数 (tiktoken Java)
    implementation("cn.hutool:hutool-core:5.8.27")
    implementation("com.google.guava:guava:33.2.0-jre")
}
```

### 3.3 `settings.gradle.kts`

```kotlin
rootProject.name = "llm-gateway"
include("gateway-api", "gateway-core", "gateway-admin", "gateway-billing")
```

---

## 四、核心模块详细设计

### 4.1 统一接口定义 (`LLMProvider.java`)

```java
package com.llm.gateway.provider;

import com.llm.gateway.api.dto.*;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

/**
 * 大模型供应商统一接口
 * 所有供应商适配器必须实现此接口
 */
public interface LLMProvider {

    /** 供应商标识 (openai / anthropic / google ...) */
    String name();

    /** 非流式对话 */
    Mono<ChatResponse> chatCompletion(ChatRequest request);

    /** 流式对话 — 返回 SSE Chunk 的 Flux 流 */
    Flux<ChatChunk> chatCompletionStream(ChatRequest request);

    /** 获取可用模型列表 */
    Mono<List<ModelInfo>> listModels();

    /** 健康检查 */
    Mono<Void> healthCheck();

    /** Token 计数 */
    int countTokens(List<Message> messages, String model);
}
```

### 4.2 统一 DTO (使用 Java Record)

```java
package com.llm.gateway.api.dto;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.fasterxml.jackson.annotation.JsonProperty;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import java.util.List;
import java.util.Map;

// ===================== 请求 =====================

@JsonInclude(JsonInclude.Include.NON_NULL)
public record ChatRequest(
    @NotBlank String model,
    @NotEmpty List<Message> messages,
    Boolean stream,
    Double temperature,
    @JsonProperty("top_p") Double topP,
    @JsonProperty("max_tokens") Integer maxTokens,
    List<String> stop,
    List<Tool> tools,
    @JsonProperty("tool_choice") Object toolChoice,
    @JsonProperty("response_format") ResponseFormat responseFormat,
    @JsonProperty("frequency_penalty") Double frequencyPenalty,
    @JsonProperty("presence_penalty") Double presencePenalty,
    String user
) {
    /** 是否流式请求 */
    public boolean isStream() {
        return Boolean.TRUE.equals(stream);
    }
}

public record Message(
    String role,
    Object content,           // String 或 List<ContentPart> (多模态)
    String name,
    @JsonProperty("tool_calls") List<ToolCall> toolCalls,
    @JsonProperty("tool_call_id") String toolCallId
) {}

public record ContentPart(
    String type,              // "text" / "image_url"
    String text,
    @JsonProperty("image_url") ImageURL imageUrl
) {}

public record ImageURL(String url, String detail) {}

public record Tool(String type, Function function) {}
public record Function(String name, String description, Object parameters) {}
public record ToolCall(String id, String type, Function function) {}
public record ResponseFormat(String type) {}

// ===================== 响应 =====================

public record ChatResponse(
    String id,
    String object,
    long created,
    String model,
    List<Choice> choices,
    Usage usage
) {}

public record Choice(
    int index,
    Message message,
    @JsonProperty("finish_reason") String finishReason
) {}

public record Usage(
    @JsonProperty("prompt_tokens") int promptTokens,
    @JsonProperty("completion_tokens") int completionTokens,
    @JsonProperty("total_tokens") int totalTokens
) {}

// ===================== 流式 Chunk =====================

public record ChatChunk(
    String id,
    String object,
    long created,
    String model,
    List<ChunkChoice> choices,
    Usage usage                   // 最后一个 chunk 包含
) {}

public record ChunkChoice(
    int index,
    Delta delta,
    @JsonProperty("finish_reason") String finishReason
) {}

public record Delta(
    String role,
    String content,
    @JsonProperty("tool_calls") List<ToolCall> toolCalls
) {}
```

### 4.3 OpenAI 适配器 (`OpenAIProvider.java`)

```java
package com.llm.gateway.provider.openai;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.llm.gateway.api.dto.*;
import com.llm.gateway.provider.AbstractProvider;
import com.llm.gateway.provider.LLMProvider;
import lombok.extern.slf4j.Slf4j;
import org.springframework.http.MediaType;
import org.springframework.http.codec.ServerSentEvent;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

import java.time.Duration;
import java.util.List;

@Slf4j
public class OpenAIProvider extends AbstractProvider implements LLMProvider {

    private final WebClient webClient;
    private final ObjectMapper objectMapper;
    private final String apiKey;

    public OpenAIProvider(String baseUrl, String apiKey, ObjectMapper objectMapper) {
        this.apiKey = apiKey;
        this.objectMapper = objectMapper;
        this.webClient = WebClient.builder()
                .baseUrl(baseUrl)
                .defaultHeader("Authorization", "Bearer " + apiKey)
                .defaultHeader("Content-Type", "application/json")
                .codecs(cfg -> cfg.defaultCodecs().maxInMemorySize(16 * 1024 * 1024))
                .build();
    }

    @Override
    public String name() { return "openai"; }

    @Override
    public Mono<ChatResponse> chatCompletion(ChatRequest request) {
        return webClient.post()
                .uri("/v1/chat/completions")
                .bodyValue(withStream(request, false))
                .retrieve()
                .onStatus(status -> status.isError(), resp ->
                    resp.bodyToMono(String.class)
                        .flatMap(body -> Mono.error(parseProviderError(resp.statusCode(), body)))
                )
                .bodyToMono(ChatResponse.class)
                .timeout(Duration.ofSeconds(120));
    }

    @Override
    public Flux<ChatChunk> chatCompletionStream(ChatRequest request) {
        return webClient.post()
                .uri("/v1/chat/completions")
                .bodyValue(withStreamOptions(request))
                .accept(MediaType.TEXT_EVENT_STREAM)
                .retrieve()
                .onStatus(status -> status.isError(), resp ->
                    resp.bodyToMono(String.class)
                        .flatMap(body -> Mono.error(parseProviderError(resp.statusCode(), body)))
                )
                .bodyToFlux(String.class)                // 逐行接收 SSE data
                .filter(line -> !line.isBlank() && !line.equals("[DONE]"))
                .map(data -> {
                    try {
                        return objectMapper.readValue(data, ChatChunk.class);
                    } catch (Exception e) {
                        throw new RuntimeException("Failed to parse chunk: " + data, e);
                    }
                })
                .timeout(Duration.ofSeconds(30), Flux.empty())  // 单 chunk 超时
                .doOnError(e -> log.error("OpenAI stream error", e));
    }

    @Override
    public Mono<Void> healthCheck() {
        return webClient.get()
                .uri("/v1/models")
                .retrieve()
                .bodyToMono(Void.class)
                .timeout(Duration.ofSeconds(5));
    }

    @Override
    public Mono<List<ModelInfo>> listModels() {
        return webClient.get()
                .uri("/v1/models")
                .retrieve()
                .bodyToMono(OpenAIModelList.class)
                .map(OpenAITransformer::toModelInfoList);
    }

    /** 注入 stream=true + stream_options */
    private Map<String, Object> withStreamOptions(ChatRequest request) {
        var map = objectMapper.convertValue(request, new TypeReference<Map<String, Object>>() {});
        map.put("stream", true);
        map.put("stream_options", Map.of("include_usage", true));
        return map;
    }
}
```

### 4.4 Anthropic 适配器 (`AnthropicProvider.java`)

```java
package com.llm.gateway.provider.anthropic;

import com.llm.gateway.api.dto.*;
import com.llm.gateway.provider.LLMProvider;
import com.llm.gateway.provider.anthropic.dto.*;
import lombok.extern.slf4j.Slf4j;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

@Slf4j
public class AnthropicProvider implements LLMProvider {

    private final WebClient webClient;
    private final AnthropicTransformer transformer;

    public AnthropicProvider(String baseUrl, String apiKey) {
        this.transformer = new AnthropicTransformer();
        this.webClient = WebClient.builder()
                .baseUrl(baseUrl)
                .defaultHeader("x-api-key", apiKey)
                .defaultHeader("anthropic-version", "2023-06-01")
                .defaultHeader("Content-Type", "application/json")
                .build();
    }

    @Override
    public String name() { return "anthropic"; }

    @Override
    public Mono<ChatResponse> chatCompletion(ChatRequest request) {
        // 1. OpenAI 格式 → Anthropic 格式
        AnthropicRequest anthReq = transformer.toAnthropicRequest(request);

        return webClient.post()
                .uri("/v1/messages")
                .bodyValue(anthReq)
                .retrieve()
                .bodyToMono(AnthropicResponse.class)
                // 2. Anthropic 格式 → OpenAI 统一格式
                .map(transformer::toUnifiedResponse);
    }

    @Override
    public Flux<ChatChunk> chatCompletionStream(ChatRequest request) {
        AnthropicRequest anthReq = transformer.toAnthropicStreamRequest(request);

        return webClient.post()
                .uri("/v1/messages")
                .bodyValue(anthReq)
                .accept(MediaType.TEXT_EVENT_STREAM)
                .retrieve()
                .bodyToFlux(String.class)
                .filter(data -> !data.isBlank())
                // Anthropic SSE 事件类型: message_start / content_block_delta / message_stop
                .flatMap(transformer::toUnifiedChunk);
    }

    @Override
    public Mono<Void> healthCheck() {
        // Anthropic 无 /models 接口，发一个轻量请求验证
        return webClient.post()
                .uri("/v1/messages")
                .bodyValue(Map.of(
                    "model", "claude-haiku-4-20250414",
                    "max_tokens", 1,
                    "messages", List.of(Map.of("role", "user", "content", "hi"))
                ))
                .retrieve()
                .bodyToMono(Void.class)
                .timeout(Duration.ofSeconds(10));
    }
}
```

### 4.5 Anthropic 协议转换器 (`AnthropicTransformer.java`)

```java
package com.llm.gateway.provider.anthropic;

import com.llm.gateway.api.dto.*;
import com.llm.gateway.provider.anthropic.dto.*;

import java.util.ArrayList;
import java.util.List;

/**
 * OpenAI 协议 ↔ Anthropic Messages API 双向转换
 *
 * 核心差异:
 * 1. system 消息: OpenAI 放在 messages 内, Anthropic 是顶层字段
 * 2. content 格式: Anthropic 要求 content 为 ContentBlock 数组
 * 3. max_tokens: Anthropic 强制必填
 * 4. 流式事件: Anthropic 使用 event type 区分, 非纯 data 行
 */
public class AnthropicTransformer {

    /** 统一请求 → Anthropic 请求 */
    public AnthropicRequest toAnthropicRequest(ChatRequest req) {
        var builder = AnthropicRequest.builder()
                .model(req.model())
                .maxTokens(req.maxTokens() != null ? req.maxTokens() : 4096) // 必填
                .temperature(req.temperature())
                .topP(req.topP())
                .stream(false);

        // 提取 system (Anthropic 的 system 是独立顶层字段)
        var systemParts = new ArrayList<String>();
        var messages = new ArrayList<AnthropicMessage>();

        for (Message msg : req.messages()) {
            if ("system".equals(msg.role())) {
                systemParts.add(extractText(msg.content()));
            } else {
                messages.add(convertMessage(msg));
            }
        }

        if (!systemParts.isEmpty()) {
            builder.system(String.join("\n", systemParts));
        }
        builder.messages(messages);

        // 转换 tools
        if (req.tools() != null && !req.tools().isEmpty()) {
            builder.tools(req.tools().stream()
                    .map(this::convertTool)
                    .toList());
        }

        return builder.build();
    }

    /** Anthropic 响应 → 统一响应 */
    public ChatResponse toUnifiedResponse(AnthropicResponse resp) {
        // 合并所有 text content blocks
        String content = resp.content().stream()
                .filter(block -> "text".equals(block.type()))
                .map(AnthropicContentBlock::text)
                .collect(Collectors.joining());

        var message = new Message("assistant", content, null, null, null);
        var choice = new Choice(0, message, mapStopReason(resp.stopReason()));
        var usage = new Usage(
                resp.usage().inputTokens(),
                resp.usage().outputTokens(),
                resp.usage().inputTokens() + resp.usage().outputTokens()
        );
        return new ChatResponse(resp.id(), "chat.completion",
                System.currentTimeMillis() / 1000, resp.model(),
                List.of(choice), usage);
    }

    /** Anthropic 流式事件 → 统一 Chunk (可能产生 0 或 1 个 Chunk) */
    public Flux<ChatChunk> toUnifiedChunk(String rawEvent) {
        // Anthropic 事件格式: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Hello"}}
        var event = parseEvent(rawEvent);
        return switch (event.type()) {
            case "content_block_delta" -> {
                String text = event.delta().text();
                var delta = new Delta(null, text, null);
                var choice = new ChunkChoice(0, delta, null);
                yield Flux.just(new ChatChunk(event.messageId(), "chat.completion.chunk",
                        System.currentTimeMillis() / 1000, event.model(),
                        List.of(choice), null));
            }
            case "message_delta" -> {
                // 包含 usage 信息
                var usage = new Usage(event.usage().inputTokens(),
                        event.usage().outputTokens(),
                        event.usage().inputTokens() + event.usage().outputTokens());
                var delta = new Delta(null, null, null);
                var choice = new ChunkChoice(0, delta, mapStopReason(event.delta().stopReason()));
                yield Flux.just(new ChatChunk(event.messageId(), "chat.completion.chunk",
                        System.currentTimeMillis() / 1000, event.model(),
                        List.of(choice), usage));
            }
            default -> Flux.empty(); // message_start / ping 等忽略
        };
    }

    private AnthropicMessage convertMessage(Message msg) {
        List<AnthropicContentBlock> blocks = new ArrayList<>();

        if (msg.content() instanceof String text) {
            blocks.add(AnthropicContentBlock.ofText(text));
        } else if (msg.content() instanceof List<?> parts) {
            for (Object part : parts) {
                if (part instanceof ContentPart cp) {
                    blocks.add(convertContentPart(cp));
                }
            }
        }
        return new AnthropicMessage(msg.role(), blocks);
    }

    private AnthropicContentBlock convertContentPart(ContentPart part) {
        return switch (part.type()) {
            case "text" -> AnthropicContentBlock.ofText(part.text());
            case "image_url" -> AnthropicContentBlock.ofImage(part.imageUrl().url());
            default -> throw new IllegalArgumentException("Unknown content part type: " + part.type());
        };
    }

    private String mapStopReason(String anthropicReason) {
        return switch (anthropicReason) {
            case "end_turn" -> "stop";
            case "max_tokens" -> "length";
            case "tool_use" -> "tool_calls";
            default -> anthropicReason;
        };
    }
}
```

### 4.6 路由引擎 (`RouteEngine.java`)

```java
package com.llm.gateway.router;

import com.llm.gateway.api.dto.ChatRequest;
import com.llm.gateway.router.strategy.RouteStrategy;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Component;

import java.util.*;

@Slf4j
@Component
@RequiredArgsConstructor
public class RouteEngine {

    private final ModelResolver modelResolver;
    private final CapabilityFilter capabilityFilter;
    private final AvailabilityFilter availabilityFilter;
    private final Map<String, RouteStrategy> strategies;
    private final LoadBalancer loadBalancer;

    /**
     * 五级路由管线：模型解析 → 能力筛选 → 可用性过滤 → 策略排序 → 负载均衡
     */
    public RouteResult route(ChatRequest request, TenantRouteConfig tenantConfig) {

        // Step 1: 模型解析 — 别名/分组/等价替换
        List<RouteCandidate> candidates = modelResolver.resolve(request.model(), tenantConfig);
        log.debug("Step1 resolved {} candidates for model={}", candidates.size(), request.model());

        // Step 2: 能力筛选 — vision/tools/context_length 等
        candidates = capabilityFilter.filter(candidates, request);
        log.debug("Step2 capability filtered to {} candidates", candidates.size());

        // Step 3: 可用性过滤 — 剔除 UNHEALTHY 实例
        candidates = availabilityFilter.filter(candidates);
        log.debug("Step3 availability filtered to {} candidates", candidates.size());

        if (candidates.isEmpty()) {
            throw new BizException(ErrorCode.NO_AVAILABLE_MODEL,
                    "No available model for: " + request.model());
        }

        // Step 4: 策略排序
        String strategyName = tenantConfig.getStrategy();
        RouteStrategy strategy = strategies.getOrDefault(strategyName,
                strategies.get("balanced"));
        candidates = strategy.score(candidates, request);
        candidates.sort(Comparator.comparingDouble(RouteCandidate::getScore).reversed());

        // Step 5: 负载均衡 — 同分候选间加权轮询
        RouteCandidate primary = loadBalancer.pick(candidates);

        return RouteResult.builder()
                .provider(primary.getProvider())
                .modelId(primary.getModelId())
                .providerId(primary.getProviderId())
                .fallbackList(candidates.stream()
                        .filter(c -> !c.equals(primary))
                        .toList())
                .build();
    }
}
```

### 4.7 路由策略实现

```java
package com.llm.gateway.router.strategy;

import com.llm.gateway.api.dto.ChatRequest;
import com.llm.gateway.router.RouteCandidate;
import java.util.List;

/** 路由策略接口 */
public interface RouteStrategy {
    String name();
    List<RouteCandidate> score(List<RouteCandidate> candidates, ChatRequest request);
}

// ===================== 成本优先 =====================

@Component("cost")
public class CostStrategy implements RouteStrategy {

    @Override
    public String name() { return "cost"; }

    @Override
    public List<RouteCandidate> score(List<RouteCandidate> candidates, ChatRequest request) {
        int estimatedInput = TokenEstimator.estimateInputTokens(request.messages());
        int estimatedOutput = request.maxTokens() != null ? request.maxTokens() : 2048;

        for (var c : candidates) {
            double cost = (estimatedInput / 1000.0) * c.getModelInfo().inputPrice()
                        + (estimatedOutput / 1000.0) * c.getModelInfo().outputPrice();
            c.setScore(-cost); // 成本越低分数越高
        }
        return candidates;
    }
}

// ===================== 延迟优先 =====================

@Component("latency")
public class LatencyStrategy implements RouteStrategy {

    private final MetricsCollector metrics;

    @Override
    public String name() { return "latency"; }

    @Override
    public List<RouteCandidate> score(List<RouteCandidate> candidates, ChatRequest request) {
        for (var c : candidates) {
            double p50Ttft = metrics.getP50Ttft(c.getProviderId(), c.getModelId());
            double p50Tps = metrics.getP50TokensPerSecond(c.getProviderId(), c.getModelId());
            int estimatedOutput = request.maxTokens() != null ? request.maxTokens() : 2048;
            double estimatedLatency = p50Ttft + (estimatedOutput / p50Tps) * 1000;
            c.setScore(-estimatedLatency);
        }
        return candidates;
    }
}

// ===================== 混合策略 (默认) =====================

@Component("balanced")
public class BalancedStrategy implements RouteStrategy {

    private double wQuality = 0.4;
    private double wCost    = 0.3;
    private double wLatency = 0.2;
    private double wAvail   = 0.1;

    @Override
    public String name() { return "balanced"; }

    @Override
    public List<RouteCandidate> score(List<RouteCandidate> candidates, ChatRequest request) {
        double maxCost = candidates.stream()
                .mapToDouble(c -> estimateCost(c, request)).max().orElse(1);
        double maxLatency = candidates.stream()
                .mapToDouble(c -> getLatency(c)).max().orElse(1);

        for (var c : candidates) {
            double qualityScore = c.getModelInfo().qualityScore();
            double costScore    = 1.0 - (estimateCost(c, request) / maxCost);
            double latencyScore = 1.0 - (getLatency(c) / maxLatency);
            double availScore   = getSuccessRate(c);

            c.setScore(
                wQuality * qualityScore +
                wCost    * costScore +
                wLatency * latencyScore +
                wAvail   * availScore
            );
        }
        return candidates;
    }
}
```

### 4.8 对话编排服务 (`ChatService.java`)

```java
package com.llm.gateway.service;

import com.llm.gateway.api.dto.*;
import com.llm.gateway.provider.LLMProvider;
import com.llm.gateway.router.RouteEngine;
import com.llm.gateway.router.RouteResult;
import com.llm.gateway.router.RouteCandidate;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

import java.time.Duration;
import java.time.Instant;

@Slf4j
@Service
@RequiredArgsConstructor
public class ChatService {

    private final RouteEngine routeEngine;
    private final BudgetService budgetService;
    private final CacheService cacheService;
    private final BillingService billingService;

    /**
     * 非流式对话主流程
     */
    public Mono<ChatResponse> chat(ChatRequest request, TenantContext tenant) {
        Instant start = Instant.now();

        // 1. 预算检查
        return budgetService.preCheck(tenant, request)
                // 2. 查询语义缓存
                .then(cacheService.get(request))
                .switchIfEmpty(Mono.defer(() -> {
                    // 3. 路由决策
                    RouteResult route = routeEngine.route(request, tenant.getRouteConfig());
                    // 4. 调用供应商 (含 Fallback)
                    return callWithFallback(request, route);
                }))
                // 5. 后处理: 计费 + 日志 + 缓存写入
                .doOnSuccess(resp -> billingService
                        .recordAsync(tenant, request, resp, start)
                        .subscribe());
    }

    /**
     * 流式对话主流程
     */
    public Flux<ChatChunk> chatStream(ChatRequest request, TenantContext tenant) {
        Instant start = Instant.now();

        return budgetService.preCheck(tenant, request)
                .thenMany(Flux.defer(() -> {
                    RouteResult route = routeEngine.route(request, tenant.getRouteConfig());
                    return streamWithFallback(request, route);
                }))
                // 流式 Token 统计 & 异步计费
                .transform(flux -> attachStreamBilling(flux, tenant, request, start));
    }

    /**
     * 带 Fallback 的非流式调用
     */
    private Mono<ChatResponse> callWithFallback(ChatRequest request, RouteResult route) {
        // 先尝试首选
        Mono<ChatResponse> primary = route.getProvider()
                .chatCompletion(request)
                .timeout(Duration.ofSeconds(120));

        // 构建 Fallback 链
        for (RouteCandidate fb : route.getFallbackList()) {
            primary = primary.onErrorResume(e -> {
                log.warn("Provider {} failed, falling back to {}: {}",
                        route.getProviderId(), fb.getProviderId(), e.getMessage());
                return fb.getProvider()
                        .chatCompletion(request)
                        .timeout(Duration.ofSeconds(120));
            });
        }
        return primary;
    }

    /**
     * 带 Fallback 的流式调用
     */
    private Flux<ChatChunk> streamWithFallback(ChatRequest request, RouteResult route) {
        Flux<ChatChunk> primary = route.getProvider()
                .chatCompletionStream(request);

        for (RouteCandidate fb : route.getFallbackList()) {
            primary = primary.onErrorResume(e -> {
                log.warn("Stream provider {} failed, falling back to {}",
                        route.getProviderId(), fb.getProviderId());
                return fb.getProvider().chatCompletionStream(request);
            });
        }
        return primary;
    }

    /**
     * 流式计费 — 统计 Token 并在流结束后异步记录
     */
    private Flux<ChatChunk> attachStreamBilling(
            Flux<ChatChunk> flux, TenantContext tenant,
            ChatRequest request, Instant start) {

        StreamTokenCounter counter = new StreamTokenCounter();
        return flux
                .doOnNext(counter::add)
                .doOnComplete(() -> billingService
                        .recordStreamAsync(tenant, request, counter.getUsage(), start)
                        .subscribe());
    }
}
```

### 4.9 Controller — 流式 SSE 端点 (`ChatController.java`)

```java
package com.llm.gateway.controller;

import com.llm.gateway.api.dto.*;
import com.llm.gateway.service.ChatService;
import com.llm.gateway.service.TenantContext;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.MediaType;
import org.springframework.http.codec.ServerSentEvent;
import org.springframework.web.bind.annotation.*;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

@Tag(name = "Chat", description = "对话补全接口 (兼容 OpenAI)")
@RestController
@RequestMapping("/v1")
@RequiredArgsConstructor
public class ChatController {

    private final ChatService chatService;

    /**
     * 对话补全 — 同时支持流式和非流式
     * 完全兼容 OpenAI POST /v1/chat/completions
     */
    @Operation(summary = "对话补全")
    @PostMapping("/chat/completions")
    public Object chatCompletions(
            @Valid @RequestBody ChatRequest request,
            @RequestAttribute("tenantContext") TenantContext tenant) {

        if (request.isStream()) {
            // 流式: 返回 SSE Flux
            return chatStream(request, tenant);
        } else {
            // 非流式: 返回 JSON Mono
            return chatService.chat(request, tenant);
        }
    }

    /**
     * 流式响应 — 返回 Server-Sent Events
     */
    private Flux<ServerSentEvent<String>> chatStream(ChatRequest request, TenantContext tenant) {
        ObjectMapper mapper = new ObjectMapper();

        return chatService.chatStream(request, tenant)
                .map(chunk -> {
                    try {
                        String json = mapper.writeValueAsString(chunk);
                        return ServerSentEvent.<String>builder()
                                .data(json)
                                .build();
                    } catch (Exception e) {
                        throw new RuntimeException("Serialize chunk failed", e);
                    }
                })
                .concatWithValues(
                        ServerSentEvent.<String>builder().data("[DONE]").build()
                );
    }
}
```

### 4.10 认证过滤器 (`AuthFilter.java`)

```java
package com.llm.gateway.filter;

import com.llm.gateway.entity.ApiKeyEntity;
import com.llm.gateway.entity.TenantEntity;
import com.llm.gateway.service.AuthService;
import com.llm.gateway.service.TenantContext;
import lombok.RequiredArgsConstructor;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Component;
import org.springframework.web.server.ServerWebExchange;
import org.springframework.web.server.WebFilter;
import org.springframework.web.server.WebFilterChain;
import reactor.core.publisher.Mono;

@Component
@Order(1)
@RequiredArgsConstructor
public class AuthFilter implements WebFilter {

    private final AuthService authService;

    @Override
    public Mono<Void> filter(ServerWebExchange exchange, WebFilterChain chain) {
        String path = exchange.getRequest().getPath().value();

        // 跳过健康检查等公开接口
        if (path.startsWith("/healthz") || path.startsWith("/readyz")
                || path.startsWith("/metrics")) {
            return chain.filter(exchange);
        }

        // 提取 API Key
        String authHeader = exchange.getRequest().getHeaders().getFirst("Authorization");
        if (authHeader == null || !authHeader.startsWith("Bearer ")) {
            return unauthorized(exchange, "Missing API key");
        }
        String apiKey = authHeader.substring(7);

        // 验证 Key 并构建租户上下文
        return authService.authenticate(apiKey)
                .flatMap(tenantContext -> {
                    exchange.getAttributes().put("tenantContext", tenantContext);
                    return chain.filter(exchange);
                })
                .onErrorResume(e -> unauthorized(exchange, e.getMessage()));
    }

    private Mono<Void> unauthorized(ServerWebExchange exchange, String message) {
        exchange.getResponse().setStatusCode(HttpStatus.UNAUTHORIZED);
        byte[] body = ("{\"error\":{\"message\":\"" + message
                + "\",\"type\":\"authentication_error\"}}").getBytes();
        return exchange.getResponse().writeWith(
                Mono.just(exchange.getResponse().bufferFactory().wrap(body)));
    }
}
```

### 4.11 限流过滤器 (`RateLimitFilter.java`)

```java
package com.llm.gateway.filter;

import com.llm.gateway.service.TenantContext;
import lombok.RequiredArgsConstructor;
import org.redisson.api.RRateLimiter;
import org.redisson.api.RateIntervalUnit;
import org.redisson.api.RateType;
import org.redisson.api.RedissonClient;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Component;
import org.springframework.web.server.ServerWebExchange;
import org.springframework.web.server.WebFilter;
import org.springframework.web.server.WebFilterChain;
import reactor.core.publisher.Mono;

@Component
@Order(2)
@RequiredArgsConstructor
public class RateLimitFilter implements WebFilter {

    private final RedissonClient redisson;

    @Override
    public Mono<Void> filter(ServerWebExchange exchange, WebFilterChain chain) {
        String path = exchange.getRequest().getPath().value();
        if (!path.startsWith("/v1/")) {
            return chain.filter(exchange);
        }

        TenantContext tenant = exchange.getAttribute("tenantContext");
        if (tenant == null) {
            return chain.filter(exchange);
        }

        return Mono.fromCallable(() -> {
                    // 三层限流: 全局 → 租户 → API Key
                    return checkLimit("rl:global", 10000)
                        && checkLimit("rl:tenant:" + tenant.getTenantId(), tenant.getRateLimit())
                        && checkLimit("rl:key:" + tenant.getApiKeyId(), tenant.getKeyRateLimit());
                })
                .flatMap(allowed -> {
                    if (allowed) {
                        return chain.filter(exchange);
                    }
                    return tooManyRequests(exchange);
                });
    }

    private boolean checkLimit(String key, int rpm) {
        RRateLimiter limiter = redisson.getRateLimiter(key);
        limiter.trySetRate(RateType.OVERALL, rpm, 1, RateIntervalUnit.MINUTES);
        return limiter.tryAcquire(1);
    }

    private Mono<Void> tooManyRequests(ServerWebExchange exchange) {
        exchange.getResponse().setStatusCode(HttpStatus.TOO_MANY_REQUESTS);
        exchange.getResponse().getHeaders().set("Retry-After", "60");
        byte[] body = "{\"error\":{\"message\":\"Rate limit exceeded\",\"type\":\"rate_limit_error\"}}".getBytes();
        return exchange.getResponse().writeWith(
                Mono.just(exchange.getResponse().bufferFactory().wrap(body)));
    }
}
```

### 4.12 预算管控服务 (`BudgetService.java`)

```java
package com.llm.gateway.service;

import com.llm.gateway.api.dto.ChatRequest;
import com.llm.gateway.exception.BizException;
import com.llm.gateway.exception.ErrorCode;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.redisson.api.RAtomicDouble;
import org.redisson.api.RedissonClient;
import org.springframework.stereotype.Service;
import reactor.core.publisher.Mono;

import java.time.Duration;
import java.time.LocalDate;
import java.time.format.DateTimeFormatter;

@Slf4j
@Service
@RequiredArgsConstructor
public class BudgetService {

    private final RedissonClient redisson;

    /**
     * 请求前预算预检
     */
    public Mono<Void> preCheck(TenantContext tenant, ChatRequest request) {
        return Mono.fromRunnable(() -> {
            if (tenant.getMonthlyBudget() <= 0) return; // 不限预算

            String key = budgetKey(tenant.getTenantId());
            RAtomicDouble counter = redisson.getAtomicDouble(key);
            double currentCost = counter.get();
            double estimatedCost = estimateRequestCost(request, tenant);

            if (currentCost + estimatedCost > tenant.getMonthlyBudget()) {
                switch (tenant.getBudgetAction()) {
                    case "reject" -> throw new BizException(ErrorCode.BUDGET_EXCEEDED,
                            "Monthly budget exceeded: " + currentCost + " / " + tenant.getMonthlyBudget());
                    case "degrade" -> log.warn("Budget near limit, will degrade model for tenant={}",
                            tenant.getTenantId());
                    case "notify" -> log.warn("Budget warning for tenant={}", tenant.getTenantId());
                }
            }

            // 80% 告警
            if (currentCost > tenant.getMonthlyBudget() * 0.8) {
                log.warn("Tenant {} budget usage at {:.1f}%",
                        tenant.getTenantId(),
                        (currentCost / tenant.getMonthlyBudget()) * 100);
            }
        });
    }

    /**
     * 请求完成后累加实际花费
     */
    public void addCost(long tenantId, double cost) {
        String key = budgetKey(tenantId);
        RAtomicDouble counter = redisson.getAtomicDouble(key);
        counter.addAndGet(cost);
        // 设置月底过期
        counter.expire(Duration.ofDays(32));
    }

    private String budgetKey(long tenantId) {
        String month = LocalDate.now().format(DateTimeFormatter.ofPattern("yyyy-MM"));
        return "budget:" + tenantId + ":" + month;
    }

    private double estimateRequestCost(ChatRequest request, TenantContext tenant) {
        int estimatedInputTokens = TokenEstimator.estimateInputTokens(request.messages());
        int estimatedOutputTokens = request.maxTokens() != null ? request.maxTokens() : 2048;
        // 使用最贵可选模型的价格作为预估上限
        return (estimatedInputTokens / 1000.0) * 0.072  // 保守估计
             + (estimatedOutputTokens / 1000.0) * 0.108;
    }
}
```

### 4.13 Kafka 异步日志/计费 (`KafkaEventPublisher.java`)

```java
package com.llm.gateway.event;

import com.fasterxml.jackson.databind.ObjectMapper;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Component;

@Slf4j
@Component
@RequiredArgsConstructor
public class KafkaEventPublisher {

    private final KafkaTemplate<String, String> kafkaTemplate;
    private final ObjectMapper objectMapper;

    private static final String TOPIC_REQUEST_LOG = "llm.request.log";
    private static final String TOPIC_BILLING = "llm.billing.event";

    /** 异步发送请求日志 */
    public void publishRequestLog(RequestLogEvent event) {
        try {
            String json = objectMapper.writeValueAsString(event);
            kafkaTemplate.send(TOPIC_REQUEST_LOG, String.valueOf(event.tenantId()), json)
                    .whenComplete((result, ex) -> {
                        if (ex != null) {
                            log.error("Failed to publish request log", ex);
                        }
                    });
        } catch (Exception e) {
            log.error("Serialize request log failed", e);
        }
    }

    /** 异步发送计费事件 */
    public void publishBillingEvent(BillingEvent event) {
        try {
            String json = objectMapper.writeValueAsString(event);
            kafkaTemplate.send(TOPIC_BILLING, String.valueOf(event.tenantId()), json);
        } catch (Exception e) {
            log.error("Serialize billing event failed", e);
        }
    }
}
```

### 4.14 TimescaleDB 日志消费者 (`RequestLogConsumer.java`)

```java
package com.llm.gateway.billing.consumer;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.llm.gateway.event.RequestLogEvent;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;

import java.util.ArrayList;
import java.util.List;

@Slf4j
@Component
@RequiredArgsConstructor
public class RequestLogConsumer {

    private final JdbcTemplate jdbcTemplate; // 复用 PostgreSQL DataSource（TimescaleDB 扩展）
    private final ObjectMapper objectMapper;

    private final List<RequestLogEvent> buffer = new ArrayList<>();
    private static final int BATCH_SIZE = 100;

    @KafkaListener(topics = "llm.request.log", groupId = "billing-service")
    public void consume(String message) {
        try {
            RequestLogEvent event = objectMapper.readValue(message, RequestLogEvent.class);
            synchronized (buffer) {
                buffer.add(event);
                if (buffer.size() >= BATCH_SIZE) {
                    flushToTimescaleDB(new ArrayList<>(buffer));
                    buffer.clear();
                }
            }
        } catch (Exception e) {
            log.error("Failed to consume request log", e);
        }
    }

    private void flushToTimescaleDB(List<RequestLogEvent> events) {
        String sql = """
                INSERT INTO request_log
                (trace_id, tenant_id, api_key_id, model_requested, model_actual,
                 provider_id, is_stream, input_tokens, output_tokens, total_tokens,
                 cost, revenue, ttft_ms, total_latency, status_code, error_type,
                 is_cache_hit, is_fallback)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                """;

        jdbcTemplate.batchUpdate(sql, events, BATCH_SIZE, (ps, event) -> {
            ps.setString(1, event.traceId());
            ps.setLong(2, event.tenantId());
            ps.setLong(3, event.apiKeyId());
            ps.setString(4, event.modelRequested());
            ps.setString(5, event.modelActual());
            ps.setString(6, event.providerId());
            ps.setBoolean(7, event.isStream());
            ps.setInt(8, event.inputTokens());
            ps.setInt(9, event.outputTokens());
            ps.setInt(10, event.totalTokens());
            ps.setDouble(11, event.cost());
            ps.setDouble(12, event.revenue());
            ps.setInt(13, event.ttftMs());
            ps.setInt(14, event.totalLatency());
            ps.setInt(15, event.statusCode());
            ps.setString(16, event.errorType());
            ps.setBoolean(17, event.isCacheHit());
            ps.setBoolean(18, event.isFallback());
        });

        log.debug("Flushed {} request logs to TimescaleDB", events.size());
    }
}
```

### 4.15 健康检查定时任务 (`HealthChecker.java`)

```java
package com.llm.gateway.router;

import com.llm.gateway.api.enums.HealthStatus;
import com.llm.gateway.provider.LLMProvider;
import com.llm.gateway.provider.ProviderRegistry;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;

@Slf4j
@Component
@RequiredArgsConstructor
public class HealthChecker {

    private final ProviderRegistry registry;

    // 供应商健康状态 & 连续失败计数
    private final Map<String, HealthStatus> statusMap = new ConcurrentHashMap<>();
    private final Map<String, AtomicInteger> failCountMap = new ConcurrentHashMap<>();

    /**
     * 每 30 秒检查所有供应商健康状态
     * 使用虚拟线程并发执行
     */
    @Scheduled(fixedDelayString = "${router.health-check-interval:30000}")
    public void checkAll() {
        registry.getAllProviders().forEach(provider -> {
            Thread.ofVirtual().name("health-" + provider.name()).start(() -> {
                try {
                    provider.healthCheck().block();
                    onSuccess(provider.name());
                } catch (Exception e) {
                    onFailure(provider.name(), e);
                }
            });
        });
    }

    private void onSuccess(String providerId) {
        failCountMap.computeIfAbsent(providerId, k -> new AtomicInteger()).set(0);
        HealthStatus current = statusMap.getOrDefault(providerId, HealthStatus.HEALTHY);
        if (current == HealthStatus.DEGRADED) {
            // 连续 3 次成功才恢复
            statusMap.put(providerId, HealthStatus.HEALTHY);
            log.info("Provider {} recovered to HEALTHY", providerId);
        } else {
            statusMap.put(providerId, HealthStatus.HEALTHY);
        }
    }

    private void onFailure(String providerId, Exception e) {
        int fails = failCountMap.computeIfAbsent(providerId, k -> new AtomicInteger())
                .incrementAndGet();
        if (fails >= 2) {
            statusMap.put(providerId, HealthStatus.UNHEALTHY);
            log.error("Provider {} marked UNHEALTHY after {} failures: {}",
                    providerId, fails, e.getMessage());
        } else {
            statusMap.put(providerId, HealthStatus.DEGRADED);
            log.warn("Provider {} DEGRADED: {}", providerId, e.getMessage());
        }
    }

    public HealthStatus getStatus(String providerId) {
        return statusMap.getOrDefault(providerId, HealthStatus.HEALTHY);
    }

    public boolean isAvailable(String providerId) {
        return getStatus(providerId) != HealthStatus.UNHEALTHY;
    }
}
```

---

## 五、配置文件

### 5.1 `application.yml`

```yaml
server:
  port: 8080
  netty:
    connection-timeout: 5s
    idle-timeout: 120s

spring:
  application:
    name: llm-gateway
  threads:
    virtual:
      enabled: true          # 启用虚拟线程

  # PostgreSQL
  datasource:
    url: jdbc:postgresql://localhost:5432/llm_gateway
    username: gateway
    password: gateway123
    hikari:
      maximum-pool-size: 50
      minimum-idle: 10
      connection-timeout: 5000

  # Flyway 数据库迁移
  flyway:
    enabled: true
    locations: classpath:db/migration

  # Kafka
  kafka:
    bootstrap-servers: localhost:9092
    producer:
      key-serializer: org.apache.kafka.common.serialization.StringSerializer
      value-serializer: org.apache.kafka.common.serialization.StringSerializer
      acks: 1
      batch-size: 16384
      linger-ms: 10
    consumer:
      group-id: billing-service
      auto-offset-reset: latest
      key-deserializer: org.apache.kafka.common.serialization.StringDeserializer
      value-deserializer: org.apache.kafka.common.serialization.StringDeserializer

  # Redis (Redisson)
  data:
    redis:
      cluster:
        nodes:
          - localhost:6379
      timeout: 3000

# MyBatis-Plus
mybatis-plus:
  configuration:
    map-underscore-to-camel-case: true
    log-impl: org.apache.ibatis.logging.slf4j.Slf4jImpl
  global-config:
    db-config:
      id-type: auto
      logic-delete-field: deleted

# ========== 业务配置 ==========

gateway:
  router:
    default-strategy: balanced
    health-check-interval: 30000      # ms
    fallback-max-retries: 2
    timeout:
      connect: 5s
      ttft: 30s
      total: 120s

  cache:
    enabled: true
    similarity-threshold: 0.95
    ttl: 24h
    max-entries: 100000

  rate-limit:
    global-rpm: 10000
    default-tenant-rpm: 60
    default-key-rpm: 60

# ========== 监控 ==========

management:
  endpoints:
    web:
      exposure:
        include: health,info,metrics,prometheus
  metrics:
    tags:
      application: ${spring.application.name}
  tracing:
    sampling:
      probability: 0.1

# ========== API 文档 ==========
springdoc:
  api-docs:
    path: /api-docs
  swagger-ui:
    path: /swagger-ui.html
```

### 5.2 `providers.yml`

```yaml
gateway:
  providers:
    openai:
      name: OpenAI
      base-url: https://api.openai.com
      api-key: ${OPENAI_API_KEY}
      priority: 100
      models:
        - id: gpt-4o
          context-window: 128000
          max-output: 16384
          input-price: 0.018
          output-price: 0.072
          capabilities: { vision: true, function-call: true, json-mode: true }
          rpm-limit: 500
        - id: gpt-4o-mini
          context-window: 128000
          max-output: 16384
          input-price: 0.00108
          output-price: 0.00432
          capabilities: { vision: true, function-call: true, json-mode: true }
          rpm-limit: 2000

    anthropic:
      name: Anthropic
      base-url: https://api.anthropic.com
      api-key: ${ANTHROPIC_API_KEY}
      priority: 90
      models:
        - id: claude-sonnet-4-20250514
          context-window: 200000
          max-output: 8192
          input-price: 0.0216
          output-price: 0.108
          capabilities: { vision: true, function-call: true, json-mode: true }
        - id: claude-haiku-4-20250414
          context-window: 200000
          max-output: 8192
          input-price: 0.00576
          output-price: 0.0288
          capabilities: { vision: true, function-call: true }

    deepseek:
      name: DeepSeek
      base-url: https://api.deepseek.com
      api-key: ${DEEPSEEK_API_KEY}
      openai-compatible: true
      priority: 80
      models:
        - id: deepseek-chat
          context-window: 128000
          max-output: 8192
          input-price: 0.001
          output-price: 0.002
          capabilities: { function-call: true, json-mode: true }

    qwen:
      name: 通义千问
      base-url: https://dashscope.aliyuncs.com/compatible-mode
      api-key: ${QWEN_API_KEY}
      openai-compatible: true
      priority: 70
      models:
        - id: qwen-max
          context-window: 131072
          max-output: 8192
          input-price: 0.028
          output-price: 0.084
          capabilities: { vision: true, function-call: true }
        - id: qwen-turbo
          context-window: 131072
          max-output: 8192
          input-price: 0.002
          output-price: 0.006
          capabilities: { function-call: true }
```

---

## 六、Dockerfile & Docker Compose

### 6.1 多阶段构建 Dockerfile

```dockerfile
# deploy/docker/Dockerfile
# ===== 构建阶段 =====
FROM gradle:8.7-jdk21-alpine AS builder
WORKDIR /build
COPY build.gradle.kts settings.gradle.kts gradle.properties ./
COPY gateway-api/build.gradle.kts gateway-api/
COPY gateway-core/build.gradle.kts gateway-core/
COPY gateway-admin/build.gradle.kts gateway-admin/
COPY gateway-billing/build.gradle.kts gateway-billing/
RUN gradle dependencies --no-daemon || true
COPY . .
RUN gradle :gateway-core:bootJar --no-daemon -x test

# ===== 运行阶段 =====
FROM eclipse-temurin:21-jre-alpine
RUN apk add --no-cache tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=builder /build/gateway-core/build/libs/gateway-core-*.jar app.jar
EXPOSE 8080

# JVM 参数: ZGC + 虚拟线程优化
ENTRYPOINT ["java", \
    "-XX:+UseZGC", \
    "-XX:+ZGenerational", \
    "-Xms512m", \
    "-Xmx2g", \
    "-XX:MaxDirectMemorySize=512m", \
    "--enable-preview", \
    "-jar", "app.jar"]
```

### 6.2 Docker Compose

```yaml
# deploy/docker-compose.yml
version: "3.9"

services:
  gateway:
    build:
      context: ../..
      dockerfile: deploy/docker/Dockerfile
    ports:
      - "8080:8080"
    env_file: .env
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
      kafka:
        condition: service_started
    environment:
      SPRING_PROFILES_ACTIVE: dev

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: llm_gateway
      POSTGRES_USER: gateway
      POSTGRES_PASSWORD: gateway123
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U gateway"]
      interval: 5s
      timeout: 3s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

  # TimescaleDB 已集成在 PostgreSQL 中，无需独立时序分析库容器

  kafka:
    image: bitnami/kafka:3.7
    ports:
      - "9092:9092"
    environment:
      KAFKA_CFG_NODE_ID: 0
      KAFKA_CFG_PROCESS_ROLES: "controller,broker"
      KAFKA_CFG_LISTENERS: "PLAINTEXT://:9092,CONTROLLER://:9093"
      KAFKA_CFG_ADVERTISED_LISTENERS: "PLAINTEXT://localhost:9092"
      KAFKA_CFG_CONTROLLER_QUORUM_VOTERS: "0@kafka:9093"
      KAFKA_CFG_CONTROLLER_LISTENER_NAMES: "CONTROLLER"

  # pgvector 已集成在 PostgreSQL 中，无需独立向量数据库容器

  jaeger:
    image: jaegertracing/all-in-one:1.57
    ports:
      - "16686:16686"
      - "14268:14268"

  grafana:
    image: grafana/grafana:10-oss
    ports:
      - "3000:3000"

  prometheus:
    image: prom/prometheus:v2.51.0
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml

volumes:
  pgdata:
```

---

## 七、JVM 调优建议

```bash
# 生产环境 JVM 参数
java \
  # GC: ZGC (亚毫秒暂停，适合流式低延迟场景)
  -XX:+UseZGC \
  -XX:+ZGenerational \

  # 内存
  -Xms1g \
  -Xmx4g \
  -XX:MaxDirectMemorySize=1g \       # Netty 堆外内存
  -XX:MaxMetaspaceSize=256m \

  # 虚拟线程
  --enable-preview \
  -Djdk.virtualThreadScheduler.parallelism=16 \

  # 网络
  -Djdk.httpclient.keepalive.timeout=120 \
  -Djdk.httpclient.connectionPoolSize=200 \

  # 日志
  -XX:+HeapDumpOnOutOfMemoryError \
  -XX:HeapDumpPath=/tmp/heapdump.hprof \
  -Xlog:gc*:file=/var/log/gc.log:time,uptime,level,tags:filecount=5,filesize=50m \

  -jar app.jar
```

---

## 八、Go vs Java 方案对比

| 维度              | Go 方案                          | Java 方案                              |
| ----------------- | -------------------------------- | -------------------------------------- |
| **并发模型**      | goroutine (轻量级)               | Virtual Thread (JDK21, 同样轻量)       |
| **内存占用**      | ~50MB 起步                       | ~200MB 起步 (JVM 开销)                |
| **GC 延迟**       | 亚毫秒级                        | ZGC 亚毫秒级 (JDK21)                  |
| **流式处理**      | 原生 channel + io.Reader         | Reactor Flux (响应式)                  |
| **部署体积**      | ~15MB 静态二进制                 | ~200MB (JRE + JAR)                    |
| **启动速度**      | < 1s                             | 3~8s (Spring Boot)                    |
| **生态丰富度**    | 中等                             | 极丰富 (Spring 全家桶)                |
| **团队上手**      | 需 Go 经验                       | Java 团队多，上手快                   |
| **企业级特性**    | 需自行集成                       | Spring 开箱即用 (事务/AOP/安全)        |
| **运维工具链**    | pprof                            | JMX / Arthas / VisualVM              |
| **适合场景**      | 极致性能、边缘部署               | 企业应用、团队 Java 为主              |

**建议**: 如果团队以 Java 为主，推荐 Java 方案；追求极致性能和轻量部署选 Go。

---

## 九、开发里程碑 (与 Go 版一致)

```
Phase 1 — MVP (核心可用)
├── Spring Boot 3.3 + WebFlux 项目骨架
├── API Key 认证 (WebFilter)
├── OpenAI Provider 适配 (WebClient 流式)
├── 基础路由 (直接模型匹配)
├── PostgreSQL + Flyway 数据模型
├── Redisson 限流
├── Kafka 异步日志
└── Docker Compose 开发环境

Phase 2 — 多供应商 + 智能路由
├── Anthropic / Gemini / 通义 / DeepSeek Adapter
├── 五级路由管线
├── Fallback (Reactor onErrorResume 链)
├── HealthChecker 定时任务
├── 模型别名 & 等价组
└── 加权轮询负载均衡

Phase 3 — 成本管控 + 计费
├── BudgetService (Redisson AtomicDouble)
├── TimescaleDB 连续聚合计费管线
├── 月度账单汇总
├── 语义缓存 (pgvector + Spring AI)
├── 成本优先路由策略
└── Admin API (Spring MVC)

Phase 4 — 运营级
├── 管理后台前端
├── Grafana + Prometheus 监控
├── 告警规则
├── 多模态文件处理 (MinIO)
├── A/B 实验
└── K8s Helm Chart

Phase 5 — 企业级增强
├── 多 Region 部署
├── Spring Security + SSO
├── Prompt 安全网关
├── 99.99% SLA
├── SDK 发布
└── API 文档站 (SpringDoc)
```
