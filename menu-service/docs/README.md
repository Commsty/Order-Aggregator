## Swagger-ui

Из **корня проекта** делаем следующее:

### Linux/MacOS:

```bash
cd services/menu-service && ./serve-docs.sh
```

### Windows:

Переходим в services/database и выполнем:

```powershell
python -m http.server 8000
```

Затем открывайте в браузере:
```
http://localhost:8000/tools/swagger-ui/
```

## Настройка переменных окружения и конфигурации сервиса

Настройка происходит в двух файлах:
- .env - для секретов
- config.yml - для кастомных настроек (будут пополняться далее)

В корне директории menu-service лежат example-файлы, пример можно брать с них (или же просто ctrl+C/ctrl+v).

## Запуск микросервиса в докер-контейнере

### Порядок действий при запуске

1) 
```bash
cd services/menu-service
```
2) 
```bash
docker compose up -d postgres
docker compose up -d minio
docker compose --build menu-service
```

Сборка займет примерно 40 секунд. После чего микросервис займет порт {MENU_SERVICE_PUBLIC_PORT} хоста и начнет мониторить входящие запросы.

### Порядок действий при остановке

```bash
^C
```
или
```bash
docker compose down
```
Используем это, если хотим просто остановить работу

Если также хотим полностью затереть данные из БД и хранилища бинарных данных:
```bash
docker compose down --volumes
```