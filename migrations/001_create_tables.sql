-- Migration: Create company and events tables
-- Version: 001
-- Description: Initial schema for company management with event tracking

-- Create schema if not exists
CREATE SCHEMA IF NOT EXISTS test;

-- Create company table
CREATE TABLE IF NOT EXISTS test.company (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    uuid TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    amount_of_employees INT NOT NULL,
    registered INT NOT NULL CHECK (registered IN (0, 1)),
    type TEXT NOT NULL CHECK (type IN ('Corporations', 'NonProfit', 'Cooperative', 'Sole Proprietorship'))
);

-- Create events table for audit trail
CREATE TABLE IF NOT EXISTS test.events (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    url TEXT NOT NULL,
    method TEXT NOT NULL,
    request TEXT,
    response TEXT
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_company_uuid ON test.company(uuid);
CREATE INDEX IF NOT EXISTS idx_company_name ON test.company(name);
CREATE INDEX IF NOT EXISTS idx_events_timestamp ON test.events(timestamp);
CREATE INDEX IF NOT EXISTS idx_events_url ON test.events(url);

-- Add comments for documentation
COMMENT ON TABLE test.company IS 'Stores company information';
COMMENT ON COLUMN test.company.id IS 'Auto-incrementing primary key';
COMMENT ON COLUMN test.company.uuid IS 'Unique identifier for external use';
COMMENT ON COLUMN test.company.name IS 'Company name (must be unique)';
COMMENT ON COLUMN test.company.description IS 'Company description (optional)';
COMMENT ON COLUMN test.company.amount_of_employees IS 'Number of employees';
COMMENT ON COLUMN test.company.registered IS 'Registration status (0=false, 1=true)';
COMMENT ON COLUMN test.company.type IS 'Company type enum';

COMMENT ON TABLE test.events IS 'Audit trail for API operations';
COMMENT ON COLUMN test.events.timestamp IS 'Time when event was created';
COMMENT ON COLUMN test.events.url IS 'API endpoint path';
COMMENT ON COLUMN test.events.method IS 'HTTP method (POST, PATCH, DELETE)';
COMMENT ON COLUMN test.events.request IS 'Request body';
COMMENT ON COLUMN test.events.response IS 'Response body';
