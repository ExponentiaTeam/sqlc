-- name: GetEmployeeWithDepartment :one
SELECT e.id, e.name as employee_name, e.salary, d.name as department_name, d.budget
FROM employees e
INNER JOIN departments d ON e.department_id = d.id
WHERE e.id = @employee_id;

-- name: ListEmployeesWithDepartments :many
SELECT e.id, e.name as employee_name, e.salary, e.hire_date, d.name as department_name
FROM employees e
INNER JOIN departments d ON e.department_id = d.id
ORDER BY e.name;

-- name: ListEmployeesWithOptionalDepartments :many
SELECT e.id, e.name as employee_name, e.salary, d.name as department_name
FROM employees e
LEFT JOIN departments d ON e.department_id = d.id
ORDER BY e.name;

-- name: ListDepartmentsWithEmployeeCount :many
SELECT d.id, d.name, COUNT(e.id) as employee_count
FROM departments d
LEFT JOIN employees e ON d.id = e.department_id
GROUP BY d.id, d.name
ORDER BY d.name;

-- name: GetEmployeeWithProjects :many
SELECT
  e.id as employee_id,
  e.name as employee_name,
  p.id as project_id,
  p.name as project_name,
  ep.role
FROM employees e
INNER JOIN employee_projects ep ON e.id = ep.employee_id
INNER JOIN projects p ON ep.project_id = p.id
WHERE e.id = @employee_id;

-- name: ListProjectsWithTeam :many
SELECT
  p.id as project_id,
  p.name as project_name,
  p.start_date,
  p.end_date,
  e.id as employee_id,
  e.name as employee_name,
  ep.role,
  d.name as department_name
FROM projects p
LEFT JOIN employee_projects ep ON p.id = ep.project_id
LEFT JOIN employees e ON ep.employee_id = e.id
LEFT JOIN departments d ON p.department_id = d.id
WHERE p.id = @project_id;

-- name: ListActiveProjectsWithDepartments :many
SELECT p.id, p.name as project_name, d.name as department_name, p.start_date
FROM projects p
INNER JOIN departments d ON p.department_id = d.id
WHERE p.end_date IS NULL
ORDER BY p.start_date DESC;

-- name: GetDepartmentStatistics :one
SELECT
  d.id,
  d.name,
  d.budget,
  COUNT(DISTINCT e.id) as employee_count,
  COUNT(DISTINCT p.id) as project_count,
  COALESCE(SUM(e.salary), 0) as total_salary
FROM departments d
LEFT JOIN employees e ON d.id = e.department_id
LEFT JOIN projects p ON d.id = p.department_id
WHERE d.id = @department_id
GROUP BY d.id, d.name, d.budget;

-- name: ListEmployeesByDepartmentWithProjectInfo :many
SELECT
  d.name as department_name,
  e.id as employee_id,
  e.name as employee_name,
  COUNT(DISTINCT ep.project_id) as project_count
FROM departments d
INNER JOIN employees e ON d.id = e.department_id
LEFT JOIN employee_projects ep ON e.id = ep.employee_id
WHERE d.id = @department_id
GROUP BY d.name, e.id, e.name
ORDER BY project_count DESC, e.name;

-- name: GetEmployeesWithSubquery :many
SELECT id, name, salary
FROM employees
WHERE department_id IN (
  SELECT id
  FROM departments
  WHERE budget > @min_budget
)
ORDER BY salary DESC;

-- name: GetTopPaidEmployeeByDepartment :many
WITH ranked_employees AS (
  SELECT
    e.id,
    e.name,
    e.salary,
    e.department_id,
    d.name as department_name,
    ROW_NUMBER() OVER (PARTITION BY e.department_id ORDER BY e.salary DESC) as rank
  FROM employees e
  INNER JOIN departments d ON e.department_id = d.id
)
SELECT id, name, salary, department_id, department_name
FROM ranked_employees
WHERE rank = 1
ORDER BY salary DESC;
