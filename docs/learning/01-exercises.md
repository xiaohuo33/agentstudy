# 01 练习清单

这一阶段不接真实模型，先用 `mock` Provider 学调用链。练习重点不是“模型回答得多聪明”，而是看懂后端怎样组织一次 AI 请求。

## 练习前准备

确认当前分支：

```bash
git branch --show-current
```

期望输出：

```text
codex/01-llm-basics
```

运行测试：

```bash
go test -count=1 ./...
```

启动服务：

```bash
go run ./cmd/server
```

默认端口是 `8080`。如果端口被占用，可以换端口：

```bash
PORT=18080 go run ./cmd/server
```

## 练习 1：健康检查

请求：

```bash
curl http://localhost:8080/healthz
```

期望看到：

```json
{"status":"ok"}
```

你要理解：

- 这个接口不经过 AI Provider。
- 它只说明服务进程正常，不能说明模型可用。

## 练习 2：普通 Chat 请求

请求：

```bash
curl -X POST http://localhost:8080/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"LLM 和普通函数有什么不同？"}]}'
```

你会看到类似：

```json
{
  "reply": "这是 mock 模型回复...",
  "usage": {
    "input_tokens": 9,
    "output_tokens": 20,
    "total_tokens": 29
  }
}
```

你要理解：

- `messages` 是模型的输入上下文。
- `reply` 是模型输出。
- `usage` 用来记录 token 消耗，真实模型通常会返回更准确的数据。

## 练习 3：多轮上下文

请求：

```bash
curl -X POST http://localhost:8080/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{
    "messages": [
      {"role":"system","content":"你是一个严谨的 AI 后端学习助手"},
      {"role":"user","content":"什么是 token？"},
      {"role":"assistant","content":"token 是模型处理文本的基本单位。"},
      {"role":"user","content":"它为什么会影响成本？"}
    ]
  }'
```

你要理解：

- 多轮对话不是模型自动记住历史，而是后端把历史消息再次传进去。
- 消息越多，占用 token 越多。
- 上下文越长，成本和延迟通常越高。

## 练习 4：流式 Chat 请求

请求：

```bash
curl -N -X POST http://localhost:8080/v1/chat/stream \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"解释一下上下文窗口"}]}'
```

你会看到类似：

```text
event: message
data: {"delta":"这是 mock "}

event: message
data: {"delta":"模型回复。当前项"}

event: done
data: {"done":true}
```

你要理解：

- SSE 是服务端持续向客户端推送事件。
- `delta` 是一段一段返回的文本。
- `done` 表示本次流式回复结束。

## 练习 5：空消息错误

请求：

```bash
curl -X POST http://localhost:8080/v1/chat \
  -H 'Content-Type: application/json' \
  -d '{"messages":[]}'
```

期望看到：

```json
{"error":"messages cannot be empty"}
```

你要理解：

- AI 后端必须先校验输入。
- 不要把明显无效的请求交给模型。

## 练习 6：阅读调用链

按这个顺序读代码：

1. [cmd/server/main.go](/Users/dingshidong/GolandProjects/agentstudy/cmd/server/main.go)
2. [internal/httpapi/server.go](/Users/dingshidong/GolandProjects/agentstudy/internal/httpapi/server.go)
3. [internal/chat/service.go](/Users/dingshidong/GolandProjects/agentstudy/internal/chat/service.go)
4. [internal/ai/provider.go](/Users/dingshidong/GolandProjects/agentstudy/internal/ai/provider.go)
5. [internal/ai/mock_provider.go](/Users/dingshidong/GolandProjects/agentstudy/internal/ai/mock_provider.go)

读完后画出这条链路：

```text
client
  -> HTTP handler
    -> chat.Service
      -> ai.Provider
        -> mockProvider
```

## 练习 7：改一个 mock 回复

在 [internal/ai/mock_provider.go](/Users/dingshidong/GolandProjects/agentstudy/internal/ai/mock_provider.go) 里找到 `reply` 方法，把回复前缀临时改成你自己的话。

改完后运行：

```bash
go test -count=1 ./...
go run ./cmd/server
```

再请求 `/v1/chat` 看结果。

练完以后可以改回来，也可以保留，重点是确认你知道模型适配层在哪里。

## 练习记录模板

你可以在本地笔记里记录：

```text
今天学的是：
我理解的 LLM 是：
我理解的 token 是：
当前项目调用链是：
我还不理解的是：
```
