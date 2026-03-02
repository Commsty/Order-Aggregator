# API Gateway

Перед запуском убедитесь, что все микросервисы поднялись и уже успешно работают.

## Запуск

Из корневой директории проекта:
-   ```bash
    cd services/api-gateway && docker compose up --build api-gateway
    ```

## Остановка
- ```bash
    docker compose down --volumes
    ```