SELECT t.id, t.title, t.status, t.priority
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
WHERE p.name = 'Учебный бэкенд' AND t.status = 'new'
ORDER BY t.priority DESC, t.id ASC;

INSERT INTO projects (name) VALUES ('Аналитика');

SELECT p.name AS project_name, COUNT(t.id) AS task_count
FROM projects AS p
LEFT JOIN tasks AS t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.id;

UPDATE tasks
SET status = 'done'
WHERE id = 2;

BEGIN;
INSERT INTO tasks (project_id, title, priority)
SELECT id, 'Тестовая задача для отката', 1
FROM projects
WHERE name = 'Учебный бэкенд';
ROLLBACK;

SELECT COUNT(*) AS tasks_count_after_rollback FROM tasks;
