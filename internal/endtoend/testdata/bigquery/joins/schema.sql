CREATE TABLE departments (
  id INT64 NOT NULL,
  name STRING NOT NULL,
  budget NUMERIC NOT NULL
);

CREATE TABLE employees (
  id INT64 NOT NULL,
  name STRING NOT NULL,
  department_id INT64 NOT NULL,
  salary NUMERIC NOT NULL,
  hire_date DATE NOT NULL
);

CREATE TABLE projects (
  id INT64 NOT NULL,
  name STRING NOT NULL,
  department_id INT64 NOT NULL,
  start_date DATE NOT NULL,
  end_date DATE
);

CREATE TABLE employee_projects (
  employee_id INT64 NOT NULL,
  project_id INT64 NOT NULL,
  role STRING NOT NULL
);
