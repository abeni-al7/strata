-- Run once as the database owner. The service role only reads and writes rows.
create table if not exists reports (
	repo       text        not null,
	head       text        not null,
	report_gz  bytea       not null,
	created_at timestamptz not null default now(),
	primary key (repo, head)
);
create index if not exists reports_created_at on reports (created_at);
