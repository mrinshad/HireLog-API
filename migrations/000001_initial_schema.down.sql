DROP INDEX IF EXISTS idx_communications_application_id;
DROP INDEX IF EXISTS idx_application_status_history_application_id;
DROP INDEX IF EXISTS idx_roles_company_id;
DROP INDEX IF EXISTS idx_companies_user_id;

DROP TABLE IF EXISTS communications;
DROP TABLE IF EXISTS application_status_history;
DROP TABLE IF EXISTS applications;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS companies;
DROP TABLE IF EXISTS users;