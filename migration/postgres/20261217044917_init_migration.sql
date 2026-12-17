-- +goose Up
create table if not exists note(
    id bigint generated always as identity primary key,
    name text not null,
    body text not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table if not exists tag(
    id bigint generated always as identity primary key,
    name text not null,
    description text not null
);

create table if not exists note_tag (
    note_id bigint references note(id) on delete cascade,
    tag_id bigint references tag(id) on delete cascade,
    primary key (note_id, tag_id)
);

-- +goose Down