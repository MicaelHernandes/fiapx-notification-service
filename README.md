# fiapx-notification-service

Serviço que avisa o usuário por e-mail quando o processamento de um vídeo **falha** (`video.failed`) ou **termina** (`video.processed`). Idempotente por `event_id` e com histórico em Postgres.

Documentação completa da arquitetura: repositório `fiapx-docs`.

## Arquitetura

```text
cmd/notification-service     composição (main)
internal/domain              Notification e templates de e-mail
internal/application         NotifyUser + portas
internal/infrastructure      postgres, smtp, messaging (rabbitmq)
internal/interfaces/metrics  /metrics, /health e InstrumentedMailer (decorator)
```

## Configuração

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `DATABASE_URL` | — | Postgres `fiapx_notifications` |
| `RABBITMQ_URL` | — | AMQP |
| `SMTP_HOST` / `SMTP_PORT` | `localhost` / `1025` | Servidor SMTP (Mailpit no ambiente local) |
| `SMTP_FROM` | `FIAP X <no-reply@fiapx.local>` | Remetente |
| `SMTP_USERNAME` / `SMTP_PASSWORD` | vazio | Autenticação opcional (PLAIN) |
| `METRICS_ADDR` | `:8082` | Métricas e health |

## Rodando

```bash
make build
make test
make coverage   # gate de 80 %
make coverage-html   # relatório navegável em coverage.html
make lint
```

## Qualidade

- Cobertura: **100 %**
- O envio é testado contra um servidor SMTP falso em memória
- Falhas de SMTP vão para `notification.video-events.dlq` depois de 3 tentativas, e são reprocessáveis com `fiapx-infra/scripts/replay-dlq.sh`
