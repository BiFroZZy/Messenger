drop database messenger;
create table users (id uuid not null primary key, name varchar(50) not null, hashpassword varchar(100) not null, created_at timestamptz default now());