# 🔗 Guía de Consumo de Servicios para Frontend - NetSubastasGo

Esta documentación describe cómo están compuestos los servicios del backend para que un frontend pueda consumirlos. Incluye endpoints REST, conexiones WebSocket y formatos de datos.

## 🌐 Configuración Base

### URLs de Servicio

- **API Base**: `http://localhost:8080`
- **WebSocket**: `ws://localhost:8080/ws`
- **Documentación Swagger**: `http://localhost:8080/swagger/index.html`

### Headers Requeridos

- `Content-Type: application/json` para requests POST

## 📡 Endpoints REST

### 1. GET `/api/products`

Obtiene la lista completa de productos en subasta.

**Respuesta:**

```json
[
  {
    "id": "string",
    "name": "string",
    "current_price": 0.0,
    "is_active": true,
    "last_bidder": "string"
  }
]
```

**Campos:**

- `id`: Identificador único del producto
- `name`: Nombre del producto
- `current_price`: Precio actual más alto
- `is_active`: Si la subasta está activa
- `last_bidder`: Nombre del último pujador

### 2. GET `/api/products/:id/bids`

Obtiene el historial completo de pujas para un producto específico.

**Parámetros:**

- `id` (path): ID del producto

**Respuesta:**

```json
{
  "bids": [
    {
      "user_id": "string",
      "user_name": "string",
      "amount": 0.0,
      "created_at": "string"
    }
  ]
}
```

**Campos de cada puja:**

- `user_id`: ID único del usuario
- `user_name`: Nombre del usuario
- `amount`: Monto de la puja
- `created_at`: Timestamp en formato ISO string

### 3. POST `/api/bid`

Envía una nueva puja para un producto.

**Request Body:**

```json
{
  "product_id": "string",
  "user_id": "string",
  "user_name": "string",
  "amount": 0.0
}
```

**Respuesta Exitosa:**

```json
{
  "success": true,
  "message": "Puja aceptada",
  "new_highest_bid": 150.0
}
```

**Respuesta de Error:**

```json
{
  "success": false,
  "message": "Error específico",
  "new_highest_bid": 0.0
}
```

**Validaciones:**

- `amount` debe ser mayor al precio actual
- `product_id`, `user_id`, `user_name` son requeridos
- La subasta debe estar activa

## 🔄 WebSocket para Tiempo Real

### Conexión

- URL: `ws://localhost:8080/ws`
- Protocolo: WebSocket nativo
- Sin autenticación requerida

### Mensajes Recibidos

El servidor envía actualizaciones automáticas cuando ocurren nuevas pujas:

```json
{
  "type": "new_bid",
  "product_id": "string",
  "user_name": "string",
  "amount": 0.0,
  "timestamp": "string"
}
```

**Campos:**

- `type`: Tipo de evento (actualmente solo "new_bid")
- `product_id`: ID del producto actualizado
- `user_name`: Nombre del usuario que pujó
- `amount`: Monto de la nueva puja
- `timestamp`: Momento de la puja

### Manejo de Conexión

- **Reconexión automática**: Implementar retry en caso de desconexión
- **Ping/Pong**: El servidor maneja keep-alive automáticamente
- **Eventos**: Escuchar `onmessage`, `onopen`, `onclose`, `onerror`
