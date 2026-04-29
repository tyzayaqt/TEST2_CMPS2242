CREATE TABLE IF NOT EXISTS feedback (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(255)  NOT NULL,
    email      VARCHAR(255)  NOT NULL,
    subject    VARCHAR(255)  NOT NULL,
    message    TEXT          NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Sample data
INSERT INTO feedback (name, email, subject, message) VALUES
    ('Hello Kitty',  'kitty@sanrio.com',   'Love the form!',    'This feedback form is super cute~'),
    ('My Melody',    'melody@sanrio.com',  'Feature request',   'Can you add star stickers please?');
