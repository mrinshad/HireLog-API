CREATE TABLE users (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE companies (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    website TEXT,
    career_page_url TEXT,
    contact_page_url TEXT,
    location TEXT,
    recruiter_name TEXT,
    hr_email TEXT,
    other_emails TEXT[],
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE roles (
    id UUID PRIMARY KEY,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    job_url TEXT,
    location TEXT,
    source TEXT,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE applications (
    id UUID PRIMARY KEY,
    role_id UUID NOT NULL UNIQUE REFERENCES roles(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    applied_date DATE,
    reply_received BOOLEAN NOT NULL DEFAULT FALSE,
    last_reply_date DATE,
    contact_person TEXT,
    contact_info TEXT,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE application_status_history (
    id UUID PRIMARY KEY,
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    notes TEXT,
    changed_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE communications (
    id UUID PRIMARY KEY,
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    communication_date TIMESTAMP NOT NULL,
    type TEXT NOT NULL,
    direction TEXT NOT NULL,
    subject TEXT,
    content TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_companies_user_id
ON companies(user_id);

CREATE INDEX idx_roles_company_id
ON roles(company_id);

CREATE INDEX idx_application_status_history_application_id
ON application_status_history(application_id);

CREATE INDEX idx_communications_application_id
ON communications(application_id);