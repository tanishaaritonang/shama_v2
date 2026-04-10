-- Task table (jalankan setelah connect ke database)

CREATE TABLE IF NOT EXISTS task (
    id integer NOT NULL,
    user_id integer,
    title character varying(255),
    description text,
    status character varying(20) DEFAULT 'pending',
    updated_at integer,
    created_at integer
);

CREATE SEQUENCE IF NOT EXISTS task_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE task_id_seq OWNED BY task.id;
ALTER TABLE ONLY task ALTER COLUMN id SET DEFAULT nextval('task_id_seq'::regclass);
ALTER TABLE ONLY task ADD CONSTRAINT task_id PRIMARY KEY (id);
ALTER TABLE ONLY task ADD CONSTRAINT task_user_id FOREIGN KEY (user_id) REFERENCES "user"(id) ON UPDATE CASCADE ON DELETE CASCADE;

-- Triggers untuk auto-update timestamps
CREATE TRIGGER create_task_created_at BEFORE INSERT ON task FOR EACH ROW EXECUTE PROCEDURE created_at_column();
CREATE TRIGGER update_task_updated_at BEFORE UPDATE ON task FOR EACH ROW EXECUTE PROCEDURE update_at_column();
