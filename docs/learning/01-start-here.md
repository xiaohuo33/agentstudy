# 01 Start Here

这是第一阶段的学习入口。目标是先建立 AI 后端的基本直觉：模型不是普通函数，模型输出不能直接相信，后端要负责校验、兜底、日志和权限。

## 学习节奏

建议分 4 次学，每次 30 到 60 分钟。

| 课次 | 主题 | 目标 | 对应材料 |
|---:|---|---|---|
| 1 | LLM 和后端函数的区别 | 明白模型输出为什么不确定 | `01-llm-basics.md` 的 LLM、模型幻觉 |
| 2 | Token、上下文窗口和消息角色 | 明白一次请求里模型到底看到了什么 | `01-llm-basics.md` 的 Token、上下文窗口 |
| 3 | temperature 和生成参数 | 明白稳定性和创造性的取舍 | `01-llm-basics.md` 的 temperature |
| 4 | 跑通当前项目调用链 | 看懂 HTTP -> Service -> Provider | `01-exercises.md` |

## 第一阶段必须掌握

- `system`、`user`、`assistant` 三种消息角色分别是什么。
- Token 为什么影响成本、速度和上下文长度。
- 上下文窗口为什么会限制多轮对话和文档问答。
- `temperature` 低和高分别适合什么场景。
- 幻觉为什么会发生，后端应该怎么防。
- 当前项目的 `/v1/chat` 和 `/v1/chat/stream` 调用链。

## 学习顺序

1. 阅读 [01-llm-basics.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-llm-basics.md)。
2. 打开 [01-glossary.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-glossary.md)，把不熟的词先扫一遍。
3. 按 [01-exercises.md](/Users/dingshidong/GolandProjects/agentstudy/docs/learning/01-exercises.md) 启动项目并跑接口。
4. 回答本文最后的自测题。
5. 如果自测能答出来，就可以进入第二阶段：模型 API 调用。

## 自测题

### 1. LLM 为什么不能当普通函数用？

要求回答到两个点：

- 相同输入也可能得到不同输出。
- 输出可能看起来合理但不可靠，需要校验和兜底。

### 2. Token 对后端有什么影响？

要求回答到三个点：

- 成本。
- 上下文窗口。
- 响应速度。

### 3. 为什么 RAG 会出现？

要求回答到两个点：

- 模型本身不知道你的私有业务数据。
- 上下文窗口有限，不能无限塞文档，需要先检索再生成。

### 4. 为什么 Tool Calling 会出现？

要求回答到两个点：

- 模型不应该直接编造实时业务数据。
- 查订单、查库存、创建任务这类动作应该走后端工具或接口。

### 5. 当前项目的一次普通聊天请求经过哪些层？

标准答案：

```text
HTTP API
  -> Chat Service
    -> AI Provider
      -> Mock Provider
```

## 本阶段完成标准

你可以用自己的话解释下面这句话，就算第一阶段过关：

> LLM 很适合做理解和生成，但它不是可信数据源；AI 后端要把模型放进受控链路里，用上下文、校验、工具、日志和兜底来让它可靠地服务业务。
