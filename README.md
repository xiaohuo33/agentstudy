# agentstudy

AI 应用后端学习项目。第一版先搭一个最小可运行的 Go 后端，用来练习模型 API 调用、流式输出、Prompt、结构化输出、Tool Calling、RAG 和 Agent。

## 技术选择

- Go 标准库 `net/http`：先掌握 HTTP、SSE、超时和错误处理本身。
- 分层单体架构：学习阶段更容易理解调用链，后续也能拆模块。
- Provider 接口：先用 `mock` 模型跑通业务流程，之后替换 OpenAI、Ollama 或其他模型。
- JSON API + SSE：覆盖普通回复和流式回复两个 AI 后端常见入口。

## 项目结构

```text
cmd/server              # 服务启动入口
internal/config         # 环境变量配置
internal/ai             # AI Provider 接口和模型适配
internal/chat           # Chat 业务逻辑
internal/httpapi        # HTTP 路由和请求响应
prompts                 # Prompt 模板
docs                    # 学习笔记和架构说明
```

## 学习分支

学习分支按模块递进，当前先在 `codex/01-llm-basics` 学第一部分。

完整分支规划见 [docs/branch-plan.md](/Users/dingshidong/GolandProjects/agentstudy/docs/branch-plan.md)。
当前学习内容见 [docs/learning/01-llm-basics.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-llm-basics.md)。
第一阶段入口见 [docs/learning/01-start-here.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-start-here.md)。

## 启动

```bash
go run ./cmd/server
```

服务默认监听 `:8080`。

## 接口

健康检查：

```bash
curl http://localhost:8080/healthz
```

普通聊天：

```bash
curl -X POST http://localhost:8080/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"我们从哪里开始？"}]}'
```

流式聊天：

```bash
curl -N -X POST http://localhost:8080/v1/chat/stream \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"用流式方式回复我"}]}'
```
