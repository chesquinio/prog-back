# Backend - Clean Architecture con Go y Chi

API backend desarrollada con Go siguiendo los principios de Clean Architecture.

## Estructura del Proyecto

```
backend/
├── cmd/
│   └── api/              # Punto de entrada de la aplicación
│       └── main.go
├── internal/
│   ├── domain/           # Entidades del dominio
│   ├── usecase/          # Lógica de negocio
│   └── delivery/
│       └── http/         # Handlers HTTP (llaman a usecases)
├── specs/                # Especificaciones de features para LLM
└── go.mod
```

## Arquitectura

Este proyecto sigue Clean Architecture:

- **domain**: Define las entidades del negocio
- **usecase**: Contiene la lógica de negocio (casos de uso)
- **delivery/http**: Handlers que reciben requests HTTP y llaman a los usecases
- **cmd/api**: Punto de entrada que inicializa el servidor y configura las rutas

## Ejecutar

```bash
go run cmd/api/main.go
```

El servidor estará disponible en `http://localhost:8080`

## Health Check

```bash
curl http://localhost:8080/health
```
