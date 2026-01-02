-- Create the users table
CREATE TABLE users (
                       id INT PRIMARY KEY,
                       username VARCHAR(50) NOT NULL,
                       email VARCHAR(100) NOT NULL
);

-- Insert some data into the users table
INSERT INTO users (id, username, email) VALUES
                                            (1, 'john_doe', 'john.doe@example.com'),
                                            (2, 'jane_smith', 'jane.smith@example.com'),
                                            (3, 'peter_jones', 'peter.jones@example.com');

-- Select all data from the users table
SELECT * FROM users;

update users set username='john' where id=1;