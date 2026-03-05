# 🚀 NetSubastasGo

Un sistema de subastas en tiempo real construido con **Go** y arquitectura de microservicios. Permite a los usuarios pujar en productos de manera interactiva, utilizando WebSockets para actualizaciones en vivo.

## 📋 Tabla de Contenidos

- [🏗️ Arquitectura](#-arquitectura)
- [�️ Variables de Entorno](#-variables-de-entorno)
- [�🛠️ Tecnologías](#️-tecnologías)
- [📁 Estructura del Proyecto](#-estructura-del-proyecto)
- [🔧 Instalación y Configuración](#-instalación-y-configuración)
- [🚀 Uso](#-uso)
- [📡 APIs y Servicios](#-apis-y-servicios)
- [🧪 Desarrollo](#-desarrollo)
- [📖 Documentación Adicional](#-documentación-adicional)

## 🏗️ Arquitectura

NetSubastasGo sigue una arquitectura de **microservicios** desacoplada, con comunicación asíncrona y en tiempo real:

- **API Gateway**: Punto de entrada único que expone APIs REST y WebSockets. Coordina las llamadas a los servicios internos.
- **Bidding Service**: Gestiona la lógica de pujas, validaciones y actualizaciones en tiempo real.
- **Catalog Service**: Administra el catálogo de productos y el historial de pujas.
- **Infraestructura**: Redis para caché/estado en tiempo real, Kafka para eventos, PostgreSQL para persistencia.

### Flujo de Datos

1. Usuario envía puja vía API Gateway (REST).
2. API Gateway reenvía a Bidding Service (gRPC).
3. Bidding Service valida y actualiza estado en Redis.
4. Evento se publica en Kafka.
5. Catalog Service consume evento y actualiza base de datos.
6. Actualizaciones se propagan vía WebSockets a clientes conectados.

## 🛡️ Variables de Entorno

Cada microservicio depende de un conjunto de variables de entorno para su configuración. Los ejemplos están disponibles en `services/<servicename>/.env.example`. Copia el archivo de ejemplo a `.env` usando el script `scripts/create_env.sh` (ver más abajo) o manualmente.

### API Gateway

- `PORT`: Puerto HTTP donde escucha el gateway (ej. `8080`).
- `CATALOG_SERVICE_ADDR`: Dirección gRPC del catalog service (`localhost:50051`).
- `BIDDING_SERVICE_ADDR`: Dirección gRPC del bidding service (`localhost:50052`).
- `REDIS_ADDR`: Dirección de Redis (`localhost:6379`).
- `REDIS_PASSWORD`: Contraseña de Redis.

### Bidding Service

- `GRPC_PORT`: Puerto gRPC (ej. `50052`).
- `CATALOG_SERVICE_ADDR`: Dirección del catalog service gRPC.
- `REDIS_ADDR`: Dirección de Redis.
- `REDIS_PASSWORD`: Contraseña de Redis.
- `KAFKA_BROKERS`: Lista de brokers Kafka (`localhost:9092`).

### Catalog Service

- `DB_HOST`: Host de PostgreSQL.
- `DB_USER`: Usuario de base de datos.
- `DB_PASSWORD`: Contraseña de la base de datos.
- `DB_NAME`: Nombre de la base de datos.
- `DB_PORT`: Puerto de PostgreSQL (ej. `5434`).
- `GRPC_PORT`: Puerto gRPC (ej. `50051`).
- `REDIS_ADDR`: Dirección de Redis.
- `REDIS_PASSWORD`: Contraseña de Redis.
- `KAFKA_BROKERS`: Lista de brokers Kafka (`localhost:9093`).

> 💡 El cargador de configuración de cada servicio usa `github.com/joho/godotenv`
> para leer automáticamente `.env` si existe. Si alguna variable crítica no se
define, el servicio fallará al inicio con un mensaje de error.

## 🛠️ Tecnologías

- **Lenguaje**: Go 1.24.3
- **Comunicación**: gRPC (Protocol Buffers)
- **API Web**: Gin Framework
- **Tiempo Real**: WebSockets + Redis Pub/Sub
- **Mensajería**: Apache Kafka (KRaft mode)
- **Base de Datos**: PostgreSQL
- **Caché**: Redis
- **Contenedorización**: Docker + Docker Compose
- **Documentación**: Swagger/OpenAPI

## 📁 Estructura del Proyecto

```
NetSubastasGo/
├── docker-compose.dev.yaml    # Configuración de servicios para desarrollo
├── go.mod                     # Dependencias del módulo Go
├── README.md                  # Esta documentación
├── api/                       # Código generado de Protocol Buffers
│   ├── bidding/               # APIs de pujas
│   └── catalog/               # APIs de catálogo
├── proto/                     # Definiciones de Protocol Buffers
│   ├── bidding.proto          # Servicio de pujas
│   └── catalog.proto          # Servicio de catálogo
└── services/                  # Microservicios
    ├── api-gateway/           # Gateway de API
    │   ├── Dockerfile
    │   ├── cmd/main.go        # Punto de entrada
    │   ├── config/            # Configuración
    │   ├── docs/              # Documentación Swagger
    │   └── internal/
    │       ├── handlers/      # Handlers HTTP
    │       ├── redis/         # Cliente Redis
    │       └── ws/            # WebSockets
    ├── bidding-service/       # Servicio de pujas
    │   ├── Dockerfile
    │   ├── cmd/main.go
    │   ├── config/
    │   └── internal/
    │       ├── client/        # Cliente gRPC para catálogo
    │       ├── kafka/         # Productor Kafka
    │       ├── redis/         # Lógica de pujas + cliente
    │       └── server/        # Servidor gRPC
    └── catalog-service/       # Servicio de catálogo
        ├── Dockerfile
        ├── cmd/main.go
        ├── config/
        └── internal/
            ├── kafka/         # Consumidor Kafka
            ├── models/        # Modelos de datos
            ├── redis/         # Cliente Redis
            ├── repository/    # Base de datos + seeds
            └── server/        # Servidor gRPC
```

## 🔧 Instalación y Configuración

### Prerrequisitos

- Docker y Docker Compose
- Go 1.24+ (opcional para desarrollo local)
- Protocol Buffers Compiler (`protoc`)

### Configuración del Entorno

1. **Clonar el repositorio**:

   ```bash
   git clone <repository-url>
   cd NetSubastasGo
   ```

2. **Generar código de Protocol Buffers**:

   ```bash
   # Generar APIs de bidding
   protoc --proto_path=proto --go_out=api/bidding --go_opt=paths=source_relative --go-grpc_out=api/bidding --go-grpc_opt=paths=source_relative bidding.proto

   # Generar APIs de catalog
   protoc --proto_path=proto --go_out=api/catalog --go_opt=paths=source_relative --go-grpc_out=api/catalog --go-grpc_opt=paths=source_relative catalog.proto
   ```

3. **Generar documentación Swagger**:

   ```bash
   go run github.com/swaggo/swag/cmd/swag@latest init -g services/api-gateway/cmd/main.go --output services/api-gateway/docs
   ```

4. **Levantar servicios con Docker**:

   ```bash
   # Construir e iniciar todos los servicios
   docker-compose -f docker-compose.dev.yaml up -d --build

   # O iniciar solo un servicio específico
   docker-compose -f docker-compose.dev.yaml up -d --build catalog-service
   ```

### Servicios Disponibles

- **API Gateway**: <http://localhost:8080>
- **Swagger Docs**: <http://localhost:8080/swagger/index.html>
- **Kafka UI**: <http://localhost:8083>
- **PostgreSQL**: localhost:5434
- **Redis**: localhost:6379

## 🚀 Uso

### Endpoints Principales

| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/api/products` | Lista todos los productos |
| GET | `/api/products/:id/bids` | Historial de pujas de un producto |
| POST | `/api/bid` | Enviar una puja |
| PATCH | `/api/products/:id/close` | Cerrar la subasta de un producto |
| PATCH | `/api/products/:id/reopen` | Reabrir la subasta de un producto |
| WS | `/ws` | Conexión WebSocket para actualizaciones en tiempo real |

### Ejemplo de Puja

```bash
curl -X POST http://localhost:8080/api/bid \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "1",
    "user_id": "user123",
    "user_name": "Juan Pérez",
    "amount": 150.00
  }'
```

### WebSockets

Conéctate a `ws://localhost:8080/ws` para recibir actualizaciones en tiempo real de pujas.

### Ejemplos de respuestas

A continuación hay ejemplos JSON de las respuestas que devuelven los endpoints y los mensajes WebSocket, para que quede claro qué campos esperar.

- **GET** `/api/products` — Lista de productos (observa `is_active` presente aunque sea `false`):

```json
[
   {
      "id": "1",
      "name": "Smartphone XYZ",
      "description": "Modelo 2025, 128GB",
      "current_price": 250.0,
      "is_active": true,
      "last_bidder": "user123"
   },
   {
      "id": "2",
      "name": "Antiguo reloj",
      "description": "Reloj de colección, sin batería",
      "current_price": 75.5,
      "is_active": false,
      "last_bidder": ""
   }
]
```

- **GET** `/api/products/:id/bids` — Historial de pujas de un producto:

```json
{
   "bids": [
      {
         "user_id": "user123",
         "user_name": "Juan Pérez",
         "amount": 150.0,
         "created_at": "2025-12-30T14:23:00Z"
      },
      {
         "user_id": "user456",
         "user_name": "María López",
         "amount": 120.0,
         "created_at": "2025-12-30T13:50:12Z"
      }
   ]
}
```

- **POST** `/api/bid` — Ejemplo de petición (ya incluido arriba) y ejemplo de respuesta del servicio de pujas:

Petición (ejemplo ya en README):

```json
{
   "product_id": "1",
   "user_id": "user123",
   "user_name": "Juan Pérez",
   "amount": 150.00
}
```

Respuesta (ejemplo):

```json
{
   "success": true,
   "message": "Puja aceptada",
   "new_highest_bid": 150.0
}
```

- **PATCH** `/api/products/:id/close` — Cerrar la subasta de un producto (ejemplo de respuesta exitosa):

```json
{
   "success": true,
   "winner_name": "Juan Pérez",
   "final_price": 150.0
}
```

Si la subasta ya está cerrada, obtendras un error:

```json
{
   "error": "la subasta ya está cerrada"
}
```

- **PATCH** `/api/products/:id/reopen` — Reabrir la subasta de un producto (ejemplo de respuesta exitosa):

```json
{
   "success": true,
   "winner_name": "Juan Pérez",
   "final_price": 150.0
}
```

Si la subasta ya está abierta, obtendras un error:

```json
{
   "error": "la subasta ya está abierta"
}
```

- **WebSocket** `/ws` — Mensajes que puedes recibir (ejemplos de eventos):

Evento cuando se realiza una puja:

```json
{
   "event": "bid_placed",
   "product_id": "1",
   "new_highest_bid": 150.0,
   "user": {
      "id": "user123",
      "name": "Juan Pérez"
   },
   "timestamp": "2025-12-30T14:23:00Z"
}
```

Evento cuando se cierra una subasta:

```json
{
   "event": "auction_closed",
   "product_id": "1",
   "winner_name": "Juan Pérez",
   "final_price": 150.0,
   "timestamp": "2025-12-30T14:25:00Z"
}
```

Evento cuando se reabre una subasta:

```json
{
   "event": "auction_reopened",
   "product_id": "1",
   "current_price": 150.0,
   "timestamp": "2025-12-30T14:30:00Z"
}
```

Estos ejemplos reflejan las estructuras definidas en los archivos protobuf y el comportamiento actual del `catalog-service` y `bidding-service`.

## 📡 APIs y Servicios

### Bidding Service (gRPC)

- **PlaceBid**: Valida y procesa pujas, actualiza estado en Redis y publica eventos en Kafka.

### Catalog Service (gRPC)

- **GetProduct**: Obtiene detalles de un producto.
- **ListProducts**: Lista todos los productos disponibles.
- **GetProductHistory**: Historial de pujas de un producto.
- **CloseAuction**: Cierra una subasta (marca producto como inactivo).
- **ReopenAuction**: Reabre una subasta (marca producto como activo).

### API Gateway (REST + WS)

Expone las funcionalidades de los servicios internos de manera unificada, con documentación Swagger completa.

## 🧪 Desarrollo

### Ejecutar Servicios Localmente

```bash
# API Gateway
cd services/api-gateway/cmd && go run main.go

# Bidding Service
cd services/bidding-service/cmd && go run main.go

# Catalog Service
cd services/catalog-service/cmd && go run main.go
```

### Variables de Entorno

Cada servicio carga configuración desde variables de entorno. Ver archivos `config/config.go` en cada servicio para detalles.

### Debugging

- Usa Kafka UI para inspeccionar mensajes.
- Logs estructurados en cada servicio.
- Health checks en Docker Compose.

## 📖 Documentación Adicional

- [Protocol Buffers Guide](https://developers.google.com/protocol-buffers)
- [gRPC Documentation](https://grpc.io/docs/)
- [Gin Web Framework](https://gin-gonic.com/)
- [Apache Kafka](https://kafka.apache.org/documentation/)
- [Redis Documentation](https://redis.io/documentation)

---

**NetSubastasGo** - Sistema de subastas escalable y en tiempo real con Go.
