\c postgres;

-- Drop existing databases
DROP DATABASE IF EXISTS bitto;


-- Create CORE database
CREATE DATABASE bitto
    WITH 
    OWNER = postgres
    TEMPLATE = template0
    ENCODING = 'UTF8'
    LC_COLLATE = 'en_US.UTF-8'
    LC_CTYPE = 'en_US.UTF-8'
    CONNECTION LIMIT = -1;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE bitto TO postgres;