# IncidentFlow

IncidentFlow — учебный DevOps/SRE-проект для мониторинга сервисов и работы с инцидентами.

Система должна уметь:

- проверять доступность внешних сервисов;
- измерять время ответа;
- фиксировать ошибки;
- открывать и закрывать инциденты;
- хранить данные в подходящих для них хранилищах;
- собирать метрики и логи;
- разворачиваться в Kubernetes через GitOps;
- автоматически проходить проверки и доставляться через CI/CD.

## Текущее состояние

Сейчас готов первый минимальный компонент — HTTP API на Go.

Реализовано:

- загрузка конфигурации из переменных окружения;
- endpoint для проверки состояния приложения;
- структурированные JSON-логи;
- тайм-ауты HTTP-сервера;
- graceful shutdown;
- unit-тесты для конфигурации и HTTP-обработчиков.

## Структура проекта

```text
incidentflow-app/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   └── httpapi/
│       ├── handler.go
│       └── handler_test.go
├── .gitignore
├── go.mod
└── README.md
```

`cmd/api` содержит точку входа в приложение.

В `internal/config` находится загрузка и проверка конфигурации.

В `internal/httpapi` находится HTTP-слой приложения.

## Запуск

По умолчанию приложение запускается на порту `8080`.

```bash
go run ./cmd/api
```

Для запуска на другом порту:

```bash
HTTP_PORT=9000 go run ./cmd/api
```

## План развития

Ближайшие этапы:

1. Dockerfile и запуск API в контейнере.
2. Docker Compose для локального окружения.
3. PostgreSQL и миграции.
4. API для добавления сервисов на мониторинг.
5. Scheduler и Redis.
6. Worker для HTTP-проверок.
7. Kafka для событий проверок и инцидентов.
8. Логика открытия и закрытия инцидентов.
9. Kubernetes и Helm.
10. Terraform и Ansible для Yandex Cloud.
11. Argo CD и GitOps.
12. CI/CD, Trivy и SonarQube.
13. Prometheus, Grafana и Alertmanager.
14. ELK, Zabbix и OpenTelemetry.
15. Vault, Keycloak, ClickHouse, MongoDB и S3.

## Планируемый стек

### Приложение

- Go
- PostgreSQL
- Redis
- Kafka
- ClickHouse
- MongoDB
- S3-compatible Object Storage

### Инфраструктура

- Docker
- Docker Compose
- Kubernetes / k3s
- Helm
- Nginx Ingress Controller
- Terraform
- Ansible
- Yandex Cloud

### GitOps и CI/CD

- Argo CD
- GitHub Actions
- Trivy
- SonarQube

### Наблюдаемость

- Prometheus
- Grafana
- Alertmanager
- Elasticsearch
- Logstash или Fluent Bit
- Kibana
- Zabbix
- OpenTelemetry

### Безопасность

- HashiCorp Vault
- Keycloak
- Kubernetes Secrets
- Sealed Secrets или External Secrets

## Зачем этот проект

Цель проекта — пройти весь путь от небольшого Go-сервиса до production-like системы:

- разработать приложение;
- упаковать его в контейнер;
- развернуть в Kubernetes;
- описать инфраструктуру кодом;
- настроить GitOps;
- добавить мониторинг, логи и алерты;
- автоматизировать тестирование, сборку и доставку.

