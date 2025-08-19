# Sistema de Registro de Usuarios

Microservicio de registro de usuarios desarrollado en Go que implementa las especificaciones definidas en [SPEC.md](SPEC.md).

## Características

- **Registro seguro de usuarios** con validación completa de datos
- **Hash de contraseñas** usando bcrypt con costo configurable
- **Validación robusta** de email, contraseña y nombre
- **Almacenamiento en memoria** para demostraciones
- **Logging estructurado** con slog
- **Graceful shutdown** para manejo de señales del sistema
- **Middleware de seguridad** y recuperación de panics
- **Tests completos** con cobertura de casos de éxito y error

## Estructura del Proyecto

```
├── cmd/users/              # Punto de entrada del servicio
│   └── main.go
├── internal/
│   ├── core/               # Entidades del dominio
│   │   └── entities.go
│   ├── http/               # Handlers y middleware HTTP
│   │   ├── handlers.go
│   │   ├── handlers_test.go
│   │   └── middleware.go
│   ├── store/              # Almacenamiento en memoria
│   │   └── mem.go
│   └── validation/         # Validadores de entrada
│       ├── validate.go
│       └── validate_test.go
├── pkg/response/           # Helpers de respuesta HTTP
│   └── response.go
├── Makefile               # Comandos de build, test y run
├── SPEC.md               # Especificaciones del sistema
└── README.md
```

## Inicio Rápido

### Compilar el servicio
```bash
make build
```

### Ejecutar tests
```bash
make test
```

### Ejecutar el servicio
```bash
make run
# o con configuración personalizada:
PORT=9000 BCRYPT_COST=10 make run
```

## Endpoints Disponibles

### Health Check
```bash
curl -sS http://localhost:8080/healthz
```

### Registro de Usuario
```bash
curl -sS -X POST http://localhost:8080/v1/users/register \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Juan Pérez",
    "email": "juan@example.com",
    "password": "MiContraseña123!"
  }'
```

### Estadísticas de Usuarios (Debug)
```bash
curl -sS http://localhost:8080/v1/users/stats
```

## Variables de Entorno

- `PORT`: Puerto del servidor (default: 8080)
- `BCRYPT_COST`: Costo de bcrypt para hash de contraseñas (default: 12, rango: 4-31)

## Criterios de Validación

### Contraseña Segura
- Mínimo 8 caracteres
- Al menos una letra mayúscula
- Al menos una letra minúscula  
- Al menos un número
- Al menos un carácter especial (!@#$%^&*()_+-=[]{}|;:,.<>?)

### Email
- Formato válido según RFC 5322
- Máximo 254 caracteres
- Único en el sistema

### Nombre
- Mínimo 2 caracteres
- Máximo 100 caracteres
- Solo letras, espacios, guiones y apostrofes
- Soporte para caracteres acentuados

## Seguridad

- Contraseñas hasheadas con bcrypt
- Validación y sanitización de todas las entradas
- No exposición de stack traces al cliente
- Headers de seguridad HTTP
- No logging de información sensible

## Testing

El proyecto incluye tests completos para:
- Validación de entrada
- Handlers HTTP
- Casos de éxito y error
- Integración end-to-end

```bash
# Ejecutar tests con cobertura
make coverage

# Ejecutar tests específicos
make test-validation
make test-http
```

## Comandos del Makefile

- `make build` - Compilar el servicio
- `make test` - Ejecutar todos los tests
- `make run` - Ejecutar el servicio
- `make coverage` - Tests con reporte de cobertura
- `make clean` - Limpiar archivos de build
- `make lint` - Ejecutar linting
- `make help` - Mostrar ayuda

## Desarrollo

El servicio está diseñado siguiendo buenas prácticas de Go:
- Estructura de proyecto limpia
- Separation of concerns
- Dependency injection
- Error wrapping
- Context handling
- Graceful shutdown