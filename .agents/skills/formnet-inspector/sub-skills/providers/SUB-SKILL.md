---
name: providers
description: "Sets up FormNET's assistant and its language model provider: OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio or a custom OpenAI-compatible address, the model, the key and where the key is kept. Use when the person wants the assistant panel, asks which provider or endpoint FormNET calls, or a key or model is refused."
---

# Providers and the assistant

## Purpose

Turn on FormNET's assistant with a provider that answers, and explain where its key lives. The assistant runs FormNET's own menu commands as its tools; it does not read flows on its own.

## The setting

Preferences, Assistant (or Window, Assistant, then Assistant settings). Stored in `[data]/settings.json` under `providers` and `assistant`, never with a key:

```json
{"providers": {"active": "opencode-zen", "list": [{"id": "opencode-zen", "kind": "preset", "name": "OpenCode", "base_url": "https://opencode.ai/inference/openai/v1", "model": "", "key_ref": "provider:opencode-zen"}]}, "assistant": {"enabled": false}}
```

| Preset | Address | Spoken as |
| --- | --- | --- |
| OpenCode | `https://opencode.ai/inference/openai/v1`, models from `https://opencode.ai/inference/v1/models` | `gpt-` models on Responses, models the list marks Anthropic on Messages at `/inference/anthropic/v1/messages`, the rest on chat completions; a stored `https://opencode.ai/zen/v1` keeps working |
| OpenCode Go | `https://opencode.ai/zen/go/v1` | chat completions |
| Anthropic | `https://api.anthropic.com/v1` | Messages |
| OpenAI, xAI, Google, OpenRouter | their `/v1` (Google: `/v1beta/openai`) | chat completions |
| Ollama, LM Studio | `http://127.0.0.1:11434/v1`, `http://127.0.0.1:1234/v1`, address editable | chat completions, no key needed |
| Your own | any http(s) address | chat completions |

## Procedure

1. Turn on the assistant (off by default).
2. Choose the provider; for Ollama, LM Studio or your own, set the address and Apply.
3. Save the key. It goes to the key store, never to a file in the data folder in plain text and never to a log.
4. List models, pick one, Apply.
5. Open Window, Assistant and ask. A command that asks first (Clear Recording, an export with secrets) still asks the person in its own dialog.

## Where keys live

- Desktop: the system keychain (macOS Keychain, Windows Credential Manager, a Linux Secret Service). Without one: `[data]/secrets.sealed`, AES-GCM, readable only by the person, its key in `~/.config/formnet/secrets.key` (Linux), `~/Library/Application Support/formnet-keys/` (macOS) or `%APPDATA%\formnet-keys\` (Windows), never beside the sealed file.
- Android: `[data]/secrets.sealed`, its key wrapped by the Android Keystore.
- A key that cannot be read is reported as an error, never as "no key", and nothing else is deleted when that happens.

## Failure modes

- "the provider answered 401": the key is wrong for that address; save it again.
- "no provider is chosen" or "no model chosen": steps 2 and 4.
- The key store error names a missing key file: the sealed file's key was removed; restore it, or remove `secrets.sealed` to start over (every saved key is then lost).
