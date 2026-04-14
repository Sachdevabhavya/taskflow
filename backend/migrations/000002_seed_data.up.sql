-- Create Test User
INSERT INTO users (id, name, email, password) 
VALUES ('11111111-1111-1111-1111-111111111111', 'Test User', 'test@example.com', '$2a$12$7kH3q6lB.A/tD.k1Yk2GaeB7D1f8V8Q5X4H6z3mJ2wT9rU0pL4C.O')
ON CONFLICT DO NOTHING;

-- Create Project
INSERT INTO projects (id, name, description, owner_id) 
VALUES ('22222222-2222-2222-2222-222222222222', 'Seed Project', 'Initial testing project', '11111111-1111-1111-1111-111111111111')
ON CONFLICT DO NOTHING;

-- Create Tasks
INSERT INTO tasks (title, status, priority, project_id, assignee_id) 
VALUES 
('Task 1: Todo', 'todo', 'high', '22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111'),
('Task 2: In Progress', 'in_progress', 'medium', '22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111'),
('Task 3: Done', 'done', 'low', '22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111');