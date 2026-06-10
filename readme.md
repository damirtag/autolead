# WhatsApp -> EspoCRM Lead Integration

Automatically creates and updates CRM Leads when someone sends a WhatsApp message for the first time.

```
WhatsApp user
    │  sends message
    ▼
Evolution API  ──webhook──▶  lead-service (Go)  ──REST──▶  EspoCRM
```

**New contact** → Lead is created with phone number, display name, and source "WhatsApp".  
**Returning contact** → Existing Lead is updated with the latest message and timestamp.  
No duplicate Leads are ever created.

---

## Stack

| Component | Purpose |
|---|---|
| [Evolution API](https://github.com/EvolutionAPI/evolution-api) | Connects to WhatsApp Business and fires webhooks |
| **lead-service** (Go + Gin) | Receives webhooks, deduplicates, calls EspoCRM API |
| [EspoCRM](https://www.espocrm.com) | Open-source CRM that stores Leads |
| MariaDB | EspoCRM database |
| PostgreSQL | Evolution API database |
| Redis | Evolution API cache |

---

## First-time setup

### 1. Start all services

```bash
cp lead-service/.env.example lead-service/.env
docker compose up -d
```

### or

```bash
make
```

EspoCRM auto-installs on first boot — takes ~2 minutes. The lead-service waits for it automatically.

### 2. Create an EspoCRM API Key

1. Open `http://localhost:8080`, log in as `admin` / `password`.
2. **Admin → API Keys → Add API Key** — pick a user with Lead permissions.
3. Copy the generated key.

### 3. Add the key to your .env

```
# lead-service/.env
ESPO_API_KEY=<paste key here>
EVOLUTION_WEBHOOK_SECRET=some-random-secret
```

```bash
docker compose restart lead-service
```

### 4. Create custom fields in EspoCRM

**Admin → Entity Manager → Lead → Fields → Add Field** for each:

| Field name | Type |
|---|---|
| `whatsappNumber` | Phone |
| `whatsappChatId` | Varchar |
| `lastMessage` | Text |
| `lastMessageDate` | DateTime |
| `csource` | Varchar |

### 5. Configure Evolution API webhook

In the Evolution API dashboard (`http://localhost:8082`), set the webhook URL for your instance:

```
URL:    http://lead-service:9090/api/webhooks/whatsapp
Header: X-Webhook-Secret: <same value as EVOLUTION_WEBHOOK_SECRET>
Events: MESSAGES_UPSERT

curl -X POST http://localhost:8082/webhook/set/{your-instance-name} \
  -H "Content-Type: application/json" \
  -H "apikey: {your-api-key}" \
  -d '{
    "webhook": {
      "enabled": true,
      "url": "http://lead-service:9090/api/webhooks/whatsapp",
      "headers": {
        "X-Webhook-Secret": "change-me"
      },
      "webhookByEvents": false,
      "webhookBase64": false,
      "events": [
        "MESSAGES_UPSERT",
        "MESSAGES_UPDATE",
        "CONNECTION_UPDATE",
        "SEND_MESSAGE"
      ]
    }
  }'
```

---

## Ports

| Service | Host port |
|---|---|
| EspoCRM | `8080` |
| EspoCRM WebSocket | `8081` |
| Evolution API | `8082` |
| lead-service | `9090` |

---

## Environment variables (lead-service)

| Variable | Required | Description |
|---|---|---|
| `ESPO_URL` | yes | EspoCRM base URL (inside Docker: `http://espocrm`) |
| `ESPO_API_KEY` | yes* | API key from EspoCRM Admin |
| `ESPO_BEARER_TOKEN` | yes* | Alternative to API key |
| `EVOLUTION_WEBHOOK_SECRET` | yes | Shared secret to validate incoming webhooks |
| `SERVER_PORT` | no | Default `9090` |
| `DEFAULT_ASSIGNED_USER_ID` | no | Auto-assign new Leads to this EspoCRM user |
| `LOG_LEVEL` | no | `info` or `debug` |

*One of `ESPO_API_KEY` or `ESPO_BEARER_TOKEN` is required. The service refuses to start without either.

---

## Health check

```bash
curl http://localhost:9090/health
# {"status":"ok"}
```
