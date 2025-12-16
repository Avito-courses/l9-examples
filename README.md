# L9 - Observability Examples

Коллекция примеров настройки observability стека для Go приложений.

## 🚀 Проекты

### 📊 Metrics
Prometheus + Grafana для сбора и визуализации метрик

**Порты:**
- Приложение: `8081`
- Grafana: `3002`
- Prometheus: `9090`

**Запуск:**
```bash
cd Metrics
docker-compose up -d
```

**Доступ:**
- Grafana: http://localhost:3002
- Prometheus: http://localhost:9090

---

### 📝 Logs (ELK Stack)
Elasticsearch + Logstash + Filebeat + Grafana

**Порты:**
- Приложение: `8080`
- Grafana: `3000`
- Elasticsearch: `9200`

**Запуск:**
```bash
cd logs_ELK_example
docker-compose up -d
```

**Доступ:**
- Grafana: http://localhost:3000

---

### 📝 Logs (ClickHouse)
ClickHouse + Vector + Grafana

**Порты:**
- Приложение: `8082`
- Grafana: `3001`
- ClickHouse: `8123`

**Запуск:**
```bash
cd logs_ClickHouse_example
docker-compose up -d
```

**Доступ:**
- Grafana: http://localhost:3001

---

### 🔍 Tracing
OpenTelemetry + OTEL Collector + Jaeger

**Порты:**
- Service1: `8083`
- Service2: `8084`
- Service3: `8085`
- Jaeger UI: `16686`
- OTEL Collector: `4317` (gRPC), `4318` (HTTP)

**Запуск:**
```bash
cd tracing
docker-compose up -d
```

**Тестирование:**
```bash
curl http://localhost:8083/order
curl http://localhost:8083/delivery
```

**Доступ:**
- Jaeger UI: http://localhost:16686

---

## 📋 Общие команды

### Запуск всех проектов одновременно
```bash
cd Metrics && docker-compose up -d && cd ..
cd logs_ELK_example && docker-compose up -d && cd ..
cd logs_ClickHouse_example && docker-compose up -d && cd ..
cd tracing && docker-compose up -d && cd ..
```

### Остановка всех проектов
```bash
cd Metrics && docker-compose down && cd ..
cd logs_ELK_example && docker-compose down && cd ..
cd logs_ClickHouse_example && docker-compose down && cd ..
cd tracing && docker-compose down && cd ..
```

### Очистка
```bash
docker system prune -af --volumes
```

---

## 🏗️ Архитектура

### Metrics
```
App → Prometheus → Grafana
```

### Logs (ELK)
```
App → File → Filebeat → Logstash → Elasticsearch → Grafana
```

### Logs (ClickHouse)
```
App → File → Vector → ClickHouse → Grafana
```

### Tracing
```
Service1 → Service2 → Service3
    ↓          ↓          ↓
    OTLP → OTEL Collector → Jaeger
```

---

## 🛠️ Технологии

- **Go 1.21**
- **Docker & Docker Compose**
- **Prometheus** - метрики
- **Grafana** - визуализация
- **Elasticsearch** - поиск и аналитика логов
- **ClickHouse** - аналитическая БД для логов
- **Vector** - сбор и трансформация данных
- **Jaeger** - визуализация трейсов
- **OpenTelemetry** - distributed tracing

---

## 📖 API

### Pizzeria (Logs & Metrics)
```bash
GET /pizza/create?name=Margherita&price=10.99
GET /pizza/get?id=1
GET /metrics
```

### Tracing Services
```bash
POST /order      # Service1 → Service2 → Service3
GET  /delivery   # Service1 → Service2 → Service3
POST /prepare    # Service2 → Service3
GET  /ingredients # Service2 → Service3
POST /cook       # Service3
GET  /courier    # Service3
```

