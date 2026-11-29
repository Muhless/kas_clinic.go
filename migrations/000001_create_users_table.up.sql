CREATE TABLE
     IF NOT EXISTS users (
          id BIGSERIAL PRIMARY KEY,
          created_at TIMESTAMP DEFAULT NOW (),
          updated_at TIMESTAMP DEFAULT NOW (),
          deleted_at TIMESTAMP
     )