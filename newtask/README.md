# Task Manager

Task CRUD application built with Laravel Go, MySQL, and server-rendered HTML templates. The JSON API is available under `/api/tasks`.

## Setup and run

Configure the MySQL connection in `.env` (`DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, `DB_PASSWORD`), then run these commands from this directory:

```sh
laravel migrate
laravel db:seed
laravel dev
```

The development server listens on `http://127.0.0.1:8000`.

## JSON API examples

```sh
# Create (201)
curl -i -X POST http://127.0.0.1:8000/api/tasks -H 'Content-Type: application/json' -d '{"title":"Write docs","done":false}'

# List (200)
curl -i http://127.0.0.1:8000/api/tasks

# Read one (200)
curl -i http://127.0.0.1:8000/api/tasks/1

# Update (200)
curl -i -X PUT http://127.0.0.1:8000/api/tasks/1 -H 'Content-Type: application/json' -d '{"title":"Write better docs","done":true}'

# Delete (204)
curl -i -X DELETE http://127.0.0.1:8000/api/tasks/1
```
