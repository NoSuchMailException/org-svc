-- +goose Up
ALTER TABLE departments
    DROP CONSTRAINT departments_parent_id_fkey,
    ADD CONSTRAINT departments_parent_id_fkey
        FOREIGN KEY (parent_id)
        REFERENCES departments(id)
        ON DELETE CASCADE;


-- +goose Down
ALTER TABLE departments
    DROP CONSTRAINT departments_parent_id_fkey,
    ADD CONSTRAINT departments_parent_id_fkey
        FOREIGN KEY (parent_id)
        REFERENCES departments(id)
        ON DELETE SET NULL;
