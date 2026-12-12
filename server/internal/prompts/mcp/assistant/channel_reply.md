{{if eq .Lang "ja"}}後続ターンで確定した結果を、この会話に最後に届いたチャンネルメッセージのスレッドへ返信します。送信先は会話に紐づいています。同じ返信を再試行する場合は同じ ref を使ってください。{{else if eq .Lang "en"}}Post a completed result from a later turn as a reply to the most recent channel message routed to this conversation. The conversation determines the destination. Reuse the same ref to retry a reply.{{else}}在后续轮次得出结论后，回贴到最近一次路由到本会话的频道消息所在话题。目标由会话绑定决定。重试同一条回复时请复用相同的 ref。{{end}}{{template "shared/mcp_language" .}}

```json
{
  "type": "object",
  "additionalProperties": false,
  "required": ["text"],
  "properties": {
    "text": {"type": "string", "minLength": 1},
    "ref": {"type": "string", "minLength": 1}
  }
}
```
