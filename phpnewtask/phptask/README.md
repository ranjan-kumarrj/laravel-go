# Task Manager

A small Laravel 13 task manager with a Blade HTML interface and JSON API. Configure MySQL connection values in `.env` and make sure the `go_lang` database exists before running migrations.

```sh
php artisan config:clear
php artisan migrate
php artisan db:seed
php artisan serve
```

The API base URL is `http://127.0.0.1:8000/api/tasks`:

```sh
# List tasks
curl http://127.0.0.1:8000/api/tasks

# Show task 1
curl http://127.0.0.1:8000/api/tasks/1

# Create a task (201 Created)
curl -X POST http://127.0.0.1:8000/api/tasks \
  -H 'Accept: application/json' -H 'Content-Type: application/json' \
  -d '{"title":"Write documentation","done":false}'

# Update task 1
curl -X PUT http://127.0.0.1:8000/api/tasks/1 \
  -H 'Accept: application/json' -H 'Content-Type: application/json' \
  -d '{"title":"Review documentation","done":true}'

# Delete task 1 (204 No Content)
curl -X DELETE http://127.0.0.1:8000/api/tasks/1 -H 'Accept: application/json'
```
