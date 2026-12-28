# MCP

kam's MCP server, for coding agents such as Claude Code and Codex. [guide.md](../guide.md#coding-agents-mcp) says how a
person connects one and what they allow it. This folder describes what goes over the wire: the protocol here, and each tool
on its own page.

The code is `internal/core/mcp/handlers_mcp.go` for the protocol and `internal/core/pilot/assistant` for the tools.

## The endpoint

| | |
| --- | --- |
| Address | `POST <KAM_ORIGIN>/mcp` |
| Protocol | JSON-RPC 2.0 in MCP's Streamable HTTP form. Every answer is `application/json`; there is no event stream |
| Versions | `2025-11-25`, `2025-06-18`, `2025-03-26`. `initialize` answers the asked one when it is on this list, else `2025-11-25` |
| Sign-in | An OAuth access token (`Authorization: Bearer …`), got by `claude mcp login` or the like. A machine account's API key also works |
| Sessions | None. Each request stands alone, so no `Mcp-Session-Id` is given or read |
| Body | One request, not a batch. Up to 64 KiB, or 1 MiB when the connection may change work |
| Caching | Every answer has `Cache-Control: no-store` |

`GET /mcp` and `DELETE /mcp` answer `405` with `Allow: POST`: there is no stream to open and no session to end. An
`MCP-Protocol-Version` header with a version not on the list gets `400`.

## Envelopes

A request:

```json
{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "get_item", "arguments": {"key": "ATL-42"}}}
```

An answer, with status `200`:

```json
{"id": 1, "jsonrpc": "2.0", "result": {…}}
```

A failure:

```json
{"error": {"code": -32602, "message": "There is no tool with that name."}, "id": 1, "jsonrpc": "2.0"}
```

A message without an `id` is a notification, such as `notifications/initialized`. It gets `202` and no body.

## Methods

| Method | Result |
| --- | --- |
| `initialize` | `protocolVersion`, `capabilities: {"tools": {}}`, `serverInfo: {"name": "kam", "title": "kam", "version": "1"}` and `instructions`, which tell the agent how to start and whether it may change work and attach files |
| `ping` | `{}` |
| `tools/list` | `tools`: the tools that this connection may use, each with `name`, `description`, `inputSchema` and `annotations` |
| `tools/call` | `content` and `isError`, below |

Every `inputSchema` is an object with `additionalProperties: false`. A field that a tool does not know, or a value of the
wrong type, fails with `The input does not match this tool's fields.`

The `annotations` say `readOnlyHint: true` for the tools that only read. The tools that change work say
`readOnlyHint: false` and `idempotentHint: false`, and `destructiveHint: true` for `update_items` and `move_item`, which
overwrite what is there. All say `openWorldHint: false`.

### tools/call

```json
{"jsonrpc": "2.0", "id": 7, "method": "tools/call", "params": {"name": "list_items", "arguments": {"project": "ATL", "due": "overdue"}}}
```

`arguments` may be left out or be `null` for a tool without required fields. The answer is always text written for the
agent to read, not JSON:

```json
{"id": 7, "jsonrpc": "2.0", "result": {"content": [{"type": "text", "text": "ATL-12 · Fix the login loop · In Progress · high · due 2026-12-20 · Robin Diaz\n"}], "isError": false}}
```

`read_file` can add an image after the text: `{"type": "image", "mimeType": "image/png", "data": "<base64>"}`.

When a tool refuses what it was given, the call still answers `200` with a result, and `isError` is `true`. The text says
what was wrong, so the agent can correct it and call again. Nothing is saved when a tool that changes work refuses.

## What a connection may use

Each tool needs one permission, which the person ticked when they connected the agent and which their role still allows.
`tools/list` shows only the tools that the connection has.

| Permission | Tools |
| --- | --- |
| `project.read` | [list_projects](list_projects.md), [search_items](search_items.md), [get_item](get_item.md), [list_items](list_items.md), [project_overview](project_overview.md), [list_cycles](list_cycles.md), [list_modules](list_modules.md), [read_file](read_file.md), [read_linked](read_linked.md), [list_members](list_members.md), [list_comments](list_comments.md), [get_comment](get_comment.md), [list_activities](list_activities.md), [list_comment_reactions](list_comment_reactions.md) |
| `wiki.read` | [search_wiki](search_wiki.md), [get_wiki_page](get_wiki_page.md) |
| `items.write` | [create_items](create_items.md), [update_items](update_items.md), [move_item](move_item.md), [upload_file](upload_file.md) |
| `comments.write` | [comment_on_item](comment_on_item.md), [react_to_comment](react_to_comment.md) |
| `memories.read` | [list_memories](list_memories.md) |
| `memories.write` | [save_memory](save_memory.md), [remove_memory](remove_memory.md) |

On top of that, a tool sees only the projects where the person may read and where the project's **AI access** is not
**Off**. It reads files only where AI access lets AI read files, and linked issues and pull requests only where it lets AI
read code. It changes work only in projects where AI access is **Read and suggest changes** and the person may edit.

## Errors

These are JSON-RPC errors, in `error`:

| Status | Code | Message | When |
| --- | --- | --- | --- |
| 400 | -32700 | `This is not valid JSON.` | The body is not JSON |
| 400 | -32600 | `Send one JSON-RPC request at a time.` | A batch, or JSON that is not one request |
| 400 | -32600 | `This is not a JSON-RPC 2.0 request.` | `jsonrpc` is not `"2.0"` |
| 400 | -32600 | `The request needs an ID and a method.` | `id` is `null`, or `method` is empty |
| 400 | -32600 | `kam does not support this protocol version. …` | The `MCP-Protocol-Version` header |
| 413 | -32600 | `The request is too long.` | Over the body limit |
| 200 | -32601 | `kam does not support this method.` | Any other method, such as `resources/list` |
| 200 | -32602 | `There is no tool with that name.` | An unknown tool, or `params` that cannot be read |
| 200 | -32602 | `This connection may not do that. …` | A tool that exists but that this connection was not allowed |
| 200 | -32603 | `kam could not complete this request.` | A fault in kam |

Signing in is checked before the request is read, and those answers are problems (`application/problem+json`, RFC 9457),
not JSON-RPC. A request without a valid token gets `401` with a `WWW-Authenticate` header whose `resource_metadata` leads
to kam's OAuth metadata at `/.well-known/oauth-protected-resource/mcp`. It gets `403` when MCP is switched off, when the
person's role does not allow **Use MCP**, or when the app is stopped.

Inside a tool's result, with `isError: true`, these come from every tool:

| Text | When |
| --- | --- |
| `The input does not match this tool's fields.` | An unknown field, a wrong type, or a value outside an enum |
| `Not found, or not available to this person.` | Missing and hidden work look the same, so neither can be told apart |
| `kam could not complete this request.` | A fault in kam, which it logs |

## Text in answers

- Lists stop at 25 entries and say so, such as `[Showing 25 of 140]`.
- Long text comes in parts of 10,000 characters, with `Part 1 of 3`. Call again with `part`.
- Mentions show as the name, such as `@Robin Diaz`, and links to work as the key, such as `#ATL-7`. A file shown inside
  text reads `[File: name]`.
- What looks like a password or key is left out before the text is cut.
- Dates are `YYYY-MM-DD` and times `YYYY-MM-DD HH:MM`, in UTC unless the answer says otherwise.

## Files

Two addresses outside `/mcp` carry the bytes of files, so they never pass through the AI service. The secret is part of
the address, because `curl` has no session. Each works for 10 minutes, and only while the agent still has its access.

| Address | What |
| --- | --- |
| `POST /api/uploads/:token` | Takes one file, of exactly the size given to [upload_file](upload_file.md), once. Answers `201` with `{"id": "…"}` |
| `GET /api/downloads/:token` | Gives one file that [read_file](read_file.md) made the address for. Answers `200` with the bytes |

Both answer problems as `application/problem+json` (RFC 9457): `404` for an address that is used or too old, `403` when the
app may no longer do this.
