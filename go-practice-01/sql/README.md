# Практическая работа №6 PostgreSQL, SQL и связанные таблицы

Курс «Бэкенд-разработка на языке Go».

## Окружение

- Операционная система: Windows 11.
- СУБД: PostgreSQL 18 (локальный сервер, клиент pgAdmin 4).
- Редактор: VS Code.

## Выполнено

Выполнены все обязательные задания и самостоятельная часть.

## Назначение таблиц и структура БД (`tasks_lab`)

База данных реализует связь «один ко многим» (1:N) между проектами и задачами:

1. **`projects`** — справочник проектов:
   - `id` (`BIGINT`, `PRIMARY KEY`) — уникальный идентификатор проекта.
   - `name` (`TEXT`, `NOT NULL`, `UNIQUE`, `CHECK`) — уникальное непустое название проекта.
   - `created_at` (`TIMESTAMPTZ`) — дата и время создания записи.
2. **`tasks`** — задачи, привязанные к конкретному проекту:
   - `id` (`BIGINT`, `PRIMARY KEY`) — уникальный идентификатор задачи.
   - `project_id` (`BIGINT`, `NOT NULL`, `REFERENCES projects(id) ON DELETE RESTRICT`) — внешний ключ на проект; запрещает удаление проекта, пока к нему привязаны задачи.
   - `title` (`TEXT`, `NOT NULL`, `CHECK`) — непустой заголовок задачи.
   - `status` (`TEXT`, `DEFAULT 'new'`, `CHECK`) — статус задачи (`'new'` или `'done'`).
   - `priority` (`SMALLINT`, `CHECK`) — приоритет от `1` до `3`.
   - `created_at` (`TIMESTAMPTZ`) — дата и время создания задачи.

## Инструкция запуска SQL-скриптов

1. Создать отдельную учебную базу данных `tasks_lab` в PostgreSQL.
2. Выполнить скрипты из папки `sql/` (или `sql/practice-06/`) строго по порядку через `psql` или Query Tool в pgAdmin 4:

```text
01_schema.sql
02_seed.sql
03_select.sql
04_mutations.sql
05_verify.sql
06_assert_constraints.sql
07_study.sql
