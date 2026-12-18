CREATE TABLE skills (
    path_id INT NOT NULL,
    name VARCHAR(150) NOT NULL,
    progress INT NOT NULL DEFAULT 0,

    CONSTRAINT pk_skills
        PRIMARY KEY (path_id, name),

    CONSTRAINT fk_skills_path
        FOREIGN KEY (path_id)
        REFERENCES paths(id)
        ON DELETE CASCADE,

    CONSTRAINT check_progress
        CHECK (progress BETWEEN 0 AND 100)
);
