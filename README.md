# CommandCode Go Proxy

<p align="center">
  <img src="assets/banner.jpg" alt="CommandCode Go Proxy" width="100%">
</p>

Proxy server kompatibel OpenAI untuk pengguna CommandCode plan **Go**.

Repository: https://github.com/nds-stack/commandcode-go-proxy

## Apa ini?

CommandCode punya beberapa plan, dan plan **Go** tidak bisa langsung akses endpoint OpenAI kompatibel.

Proxy ini solusinya. Jalankan proxy lokal ini, dan kamu bisa pakai CommandCode plan Go lewat endpoint OpenAI kompatibel.

## Install & Jalankan

```bash
git clone https://github.com/nds-stack/commandcode-go-proxy.git
cd commandcode-go-proxy
go run main.go
```

Server berjalan di `http://127.0.0.1:9173`.

Mau port/host lain?

```bash
go run main.go -port 3000 -host 0.0.0.0
```

Mau simpan API key biar tidak perlu kirim di setiap request?

```bash
go run main.go -api-key commandcode-api-key-kamu
```

## Pakai

Proxy ini expose endpoint OpenAI kompatibel. Kamu bisa pakai client OpenAI library apapun, ganti base URL ke proxy ini.

### Contoh dengan curl

```bash
curl http://127.0.0.1:9173/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer commandcode-api-key-kamu" \
  -d '{
    "model": "deepseek-v4-pro",
    "messages": [{"role": "user", "content": "Halo!"}]
  }'
```

### Contoh dengan OpenAI Python SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://127.0.0.1:9173/v1",
    api_key="commandcode-api-key-kamu"
)

response = client.chat.completions.create(
    model="deepseek-v4-pro",
    messages=[{"role": "user", "content": "Halo!"}]
)
print(response.choices[0].message.content)
```

### Streaming

```python
stream = client.chat.completions.create(
    model="deepseek-v4-pro",
    messages=[{"role": "user", "content": "Tulis puisi pendek."}],
    stream=True
)
for chunk in stream:
    if chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end="")
```

### Contoh dengan OpenCode

Proxy ini bisa dipakai sebagai provider OpenAI-compatible di [OpenCode](https://opencode.ai). Tambahkan ke `~/.config/opencode/opencode.jsonc`:

> ID provider sengaja memakai `ccproxy`, bukan `commandcode`, karena `commandcode` sudah ada di katalog bawaan OpenCode. Kalau id-nya sama, model akan muncul dobel.

```jsonc
{
  "providers": {
    "ccproxy": {
      "name": "CommandCode Go (proxy)",
      "package": "@opencode/ai/providers/openai-compatible",
      "settings": { "baseURL": "http://127.0.0.1:9173/v1" },
      "compatibility": {
        "reasoningField": "reasoning_content",
        "maxTokensField": "max_tokens"
      },
      "models": {
        "deepseek-v4.1-flash": {
          "name": "DeepSeek V4.1 Flash",
          "modelID": "deepseek/deepseek-v4.1-flash",
          "capabilities": {
            "tools": true,
            "input": ["text"],
            "output": ["text"]
          },
          "limit": { "context": 1000000, "output": 64000 }
        }
      }
    }
  }
}
```

Jalankan proxy dengan key dari `~/.commandcode/auth.json` (key disimpan di sisi proxy, OpenCode tidak perlu kredensial):

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\start-proxy.ps1
```

Lalu pilih model di `/models` (grup **CommandCode Go (proxy)**), atau langsung:

```bash
opencode run --model ccproxy/deepseek-v4.1-flash "Halo!"
```

## Endpoint

| Method | Path | Fungsi |
|--------|------|--------|
| `POST` | `/v1/chat/completions` | Chat completions (kompatibel OpenAI) |
| `POST` | `/chat/completions` | Alias yang sama |
| `POST` | `/v1/responses` | Responses API (kompatibel OpenAI) |
| `GET` | `/v1/models` | Daftar model |
| `GET` | `/v1/usage` | Sisa credit + limit 5 jam / mingguan |
| `GET` | `/v1/usage/summary` | Total pemakaian pada billing period |
| `GET` | `/v1/account` | Identitas akun (nama, email, org) |
| `GET` | `/health` | Health check |

### Cek credit

```bash
curl http://127.0.0.1:9173/v1/usage
```

```json
{
  "credits": {
    "monthlyCredits": 8.45,
    "purchasedCredits": 0,
    "freeCredits": 0,
    "belowThreshold": false
  },
  "windowLimits": {
    "fiveHour": { "used": 0.46, "cap": 3, "exceeded": false, "resetAt": 1796179166168 },
    "weekly":   { "used": 1.51, "cap": 6, "exceeded": false, "resetAt": 1796669402273 }
  }
}
```

Respons diteruskan apa adanya dari upstream, jadi field baru otomatis muncul tanpa
perlu update proxy. `resetAt` berupa epoch milidetik.

## Model

Proxy menerima full model ID dan alias pendek:

| Alias | Model |
|-------|-------|
| `deepseek-v4-pro`, `deepseek-v4`, `deepseek-pro` | `deepseek/deepseek-v4-pro` |
| `deepseek-v4-flash`, `deepseek-flash` | `deepseek/deepseek-v4-flash` |
| `deepseek-v4.1-flash`, `deepseek-v4.1`, `deepseek-v41-flash` | `deepseek/deepseek-v4.1-flash` |
| `deepseek-v4.1-flash-fast`, `deepseek-v41-flash-fast` | `deepseek/deepseek-v4.1-flash-fast` |
| `deepseek-v4-flash-fast` | `deepseek/deepseek-v4-flash-fast` |
| `deepseek-v4-flash-vision`, `deepseek-vision` | `deepseek/deepseek-v4-flash-vision-exp` |
| `minimax-m2.7`, `minimax2.7` | `MiniMaxAI/MiniMax-M2.7` |
| `minimax-m2.5`, `minimax2.5`, `minimax` | `MiniMaxAI/MiniMax-M2.5` |
| `glm-5.1` | `zai-org/GLM-5.1` |
| `glm-5` | `zai-org/GLM-5` |
| `kimi-k2.6`, `kimi2.6` | `moonshotai/Kimi-K2.6` |
| `kimi-k2.5`, `kimi2.5` | `moonshotai/Kimi-K2.5` |
| `qwen-3.6-max-preview`, `qwen3.6-max` | `Qwen/Qwen3.6-Max-Preview` |
| `qwen-3.6-plus`, `qwen3.6-plus`, `qwen3.6` | `Qwen/Qwen3.6-Plus` |
| `step-3.5-flash`, `step3.5` | `stepfun/Step-3.5-Flash` |
| `gemini-3.1-flash-lite`, `gemini-flash-lite` | `google/gemini-3.1-flash-lite` |

Nama model yang tidak dikenal diteruskan apa adanya ke CommandCode.

## API Key

Proxy cek API key dengan urutan:

1. Header `Authorization: Bearer <key>` dari request
2. Flag `-api-key` saat menjalankan proxy
3. Kalau keduanya kosong → `401 Unauthorized`

## Build

```bash
# Platform saat ini
go build -o bin/commandcode-go-proxy

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/commandcode-go-proxy.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o bin/commandcode-go-proxy
```

## Opsi Lengkap

| Flag | Default | Keterangan |
|------|---------|------------|
| `-host` | `127.0.0.1` | Host binding |
| `-port` | `9173` | Port server |
| `-api-key` | - | API key default |
| `-timeout` | `600s` | Timeout request |
| `-version` | `false` | Cek versi |

## Cara Kerja

```
Client (OpenAI SDK/curl)
        │
        ▼
┌─────────────────────┐
│  CommandCode Go     │  localhost:9173
│  Proxy              │
└────────┬────────────┘
         │ konversi format OpenAI → CommandCode
         ▼
┌─────────────────────┐
│  api.commandcode.ai │  /alpha/generate
└─────────────────────┘
```

1. Client kirim request format OpenAI
2. Proxy konversi ke format CommandCode (extract system message, map model, convert messages, normalisasi reasoning effort). `reasoning_effort` hanya dikirim kalau nilainya valid (`off`, `low`, `medium`, `high`, `xhigh`, `max`); kalau client tidak mengirim system message, proxy mengirim system minimal supaya server tidak menyuntik prompt harness bawaan (±7.6k token per request)
3. Proxy forward ke `api.commandcode.ai/alpha/generate` dengan header lengkap (session ID, version, taste-learning, project-slug)
4. Respons streaming NDJSON dari CommandCode dikonversi balik ke SSE format OpenAI
5. Retry otomatis (10x, exponential backoff) untuk error: network connection lost, gateway failed, timeout, rate limit, service unavailable, connection error
6. Idle timeout 2 menit — kalau stream tidak ada data baru, retry otomatis
7. Deteksi stream terpotong (EOF tanpa event `finish`) → retry

## Struktur Project

```
├── main.go                    # Entry point, CLI flags, startup info
├── go.mod / go.sum            # Dependencies
├── assets/
│   └── banner.jpg             # Banner
├── internal/
│   ├── api/                   # Tipe data CommandCode & OpenAI
│   │   ├── commandcode.go     # Request/response CommandCode
│   │   └── openai.go          # Request/response OpenAI
│   ├── proxy/                 # Logika proxy utama
│   │   ├── proxy.go           # Handler, streaming, retry, idle timeout
│   │   ├── convert.go         # Konversi message & tool format
│   │   └── model.go           # Pemetaan nama model
│   ├── server/                # HTTP server wrapper + graceful shutdown
│   │   └── server.go
│   ├── update/                # Cek versi terbaru dari GitHub
│   │   └── update.go
│   └── version/               # Fetch versi command-code dari npm
│       └── version.go
├── test/                      # Script testing
```

## License

MIT
