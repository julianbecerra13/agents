# Microservicio Auth

Microservicio de autenticación implementado en Go que proporciona funcionalidades de registro de usuarios.

## Características

- ✅ Endpoint de health check (`/healthz`)
- ✅ Registro de usuarios (`/v1/users/register`)
- ✅ Validaciones de email, contraseña y nombre
- ✅ Almacenamiento en memoria (thread-safe)
- ✅ Hash seguro de contraseñas con bcrypt
- ✅ Tests unitarios completos
- ✅ Graceful shutdown

## Estructura del Proyecto

```
auth/
├── cmd/auth/           # Punto de entrada de la aplicación
├── internal/
│   ├── handlers/       # Manejadores HTTP
│   ├── models/         # Modelos de datos
│   ├── storage/        # Capa de almacenamiento
│   └── validation/     # Validaciones
├── pkg/               # Paquetes públicos (vacío por ahora)
├── Makefile          # Comandos de construcción
├── go.mod            # Dependencias
└── README.md         # Este archivo
```

## Comandos Disponibles

### Construcción y Ejecución

```bash
# Instalar dependencias
make deps

# Compilar la aplicación
make build

# Ejecutar tests
make test

# Ejecutar con cobertura
make test-coverage

# Ejecutar la aplicación
make run

# Ejecutar en modo desarrollo
make dev
```

### Otros Comandos

```bash
# Verificar formato del código
make fmt

# Limpiar archivos generados
make clean

# Mostrar ayuda
make help
```

## API Endpoints

### Health Check

**GET** `/healthz`

Verifica el estado del servicio.

**Respuesta exitosa (200):**
```json
{
  "status": "ok",
  "timestamp": "2024-01-15T10:30:00Z",
  "service": "auth"
}
```

### Registro de Usuario

**POST** `/v1/users/register`

Registra un nuevo usuario en el sistema.

**Body de la petición:**
```json
{
  "name": "Juan Pérez",
  "email": "juan@example.com",
  "password": "MiContraseña123!"
}
```

**Respuesta exitosa (201):**
```json
{
  "message": "Usuario registrado exitosamente",
  "user_id": 1
}
```

**Respuesta de error (400/409):**
```json
{
  "error": "Descripción del error"
}
```

## Comandos curl para Pruebas

### 1. Health Check

```bash
curl -X GET http://localhost:8080/healthz
```

### 2. Registro de Usuario Exitoso

```bash
curl -X POST http://localhost:8080/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Juan Pérez",
    "email": "juan@example.com",
    "password": "MiContraseña123!"
  }'
```

### 3. Prueba de Email Duplicado

```bash
# Ejecutar el comando anterior primero, luego:
curl -X POST http://localhost:8080/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Ana García",
    "email": "juan@example.com",
    "password": "OtraContraseña456!"
  }'
```

### 4. Prueba de Contraseña Débil

```bash
curl -X POST http://localhost:8080/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Carlos López",
    "email": "carlos@example.com",
    "password": "123"
  }'
```

### 5. Prueba de Email Inválido

```bash
curl -X POST http://localhost:8080/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "María González",
    "email": "email-sin-arroba",
    "password": "MiContraseña789!"
  }'
```

### 6. Prueba de Nombre Vacío

```bash
curl -X POST http://localhost:8080/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "",
    "email": "test@example.com",
    "password": "MiContraseña000!"
  }'
```

### 7. Prueba de Método No Permitido

```bash
curl -X GET http://localhost:8080/v1/users/register
```

## Validaciones Implementadas

### Email
- ✅ Formato válido (contiene @ y dominio)
- ✅ No duplicados (case-insensitive)
- ✅ Longitud máxima 254 caracteres

### Contraseña
- ✅ Mínimo 8 caracteres
- ✅ Al menos una letra mayúscula
- ✅ Al menos una letra minúscula
- ✅ Al menos un número
- ✅ Al menos un carácter especial

### Nombre
- ✅ No vacío
- ✅ Mínimo 2 caracteres
- ✅ Máximo 100 caracteres
- ✅ Solo letras, espacios, guiones y apostrofes
- ✅ Soporte para caracteres con acentos

## Configuración

El servicio se ejecuta por defecto en el puerto `:8080`. Para cambiar el puerto:

```bash
PORT=3000 make run
```

## Desarrollo

Para desarrollo local, usar:

```bash
make dev
```

Este comando ejecuta la aplicación directamente con `go run` sin compilar un binario.