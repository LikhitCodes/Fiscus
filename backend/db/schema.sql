create table users(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    email Text NOT NULL UNIQUE ,
    display_name text,
    created_at timestamptz not null default now()
);

create table auth_identities(
    id bigint generated always as identity primary key ,
    user_id bigint not null references users(id) on delete cascade,
    provider text not null check ( provider in ('email','google') ),
    provider_user_id text not null,
    password_hash text,
    created_at timestamptz not null default now(),
    UNIQUE (provider,provider_user_id),
    check (
        ( provider = 'email' and password_hash is not NULL ) OR
        ( provider = 'google' and password_hash is null )
        )
);

CREATE TABLE sessions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

create table accounts(
    id bigint generated always as identity primary key,
    user_id bigint not null references users(id) on delete cascade,
    bank_name text not null,
    account_suffix text,
    account_type text,
    created_at timestamptz not null default now(),
    UNIQUE (user_id, id)
);

create table categories(
    id bigint generated always as identity primary key,
    user_id bigint not null references users(id) on delete cascade,
    name text not null ,
    unique (user_id,name),
    UNIQUE (user_id, id)
);

create table people(
    id bigint generated always as identity primary key,
    user_id bigint not null references users(id) on delete cascade,
    name text not null,
    aliases text[] not null default '{}',
    phone text,
    created_at timestamptz not null default now(),
    UNIQUE (user_id, name),
    UNIQUE (user_id, id)
);

CREATE TABLE mail_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    message_id TEXT NOT NULL,
    imap_uid BIGINT,
    raw_body TEXT,
    status TEXT NOT NULL
        CHECK (status IN ('parsed', 'failed', 'ignored')),
    error TEXT,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, message_id),
    UNIQUE (user_id, id)
);

CREATE TABLE transactions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id BIGINT,
    direction TEXT NOT NULL
        CHECK (direction IN ('debit', 'credit')),
    amount_paise BIGINT NOT NULL
        CHECK (amount_paise > 0),
    counterparty TEXT,
    channel TEXT,
    rrn TEXT,
    status TEXT NOT NULL DEFAULT 'success'
        CHECK (status IN ('success', 'pending', 'failed', 'reversed')),
    category_id BIGINT,
    note TEXT,
    occurred_at TIMESTAMPTZ NOT NULL,
    source TEXT NOT NULL
        CHECK (source IN ('email', 'manual', 'chat')),
    mail_id BIGINT,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (user_id, account_id)
        REFERENCES accounts(user_id, id),

    FOREIGN KEY (user_id, category_id)
        REFERENCES categories(user_id, id),

    FOREIGN KEY (user_id, mail_id)
        REFERENCES mail_log(user_id, id),

    UNIQUE (user_id, id)
);

CREATE TABLE ledger_entries (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    person_id BIGINT NOT NULL,

    -- Positive: they owe me
    -- Negative: I owe them
    amount_paise BIGINT NOT NULL
        CHECK (amount_paise <> 0),

    kind TEXT NOT NULL
        CHECK (
            kind IN (
                'lent',
                'borrowed',
                'repaid_by_me',
                'repaid_by_them',
                'adjustment'
            )
        ),

    reason TEXT,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    txn_id BIGINT,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (user_id, person_id)
        REFERENCES people(user_id, id),

    FOREIGN KEY (user_id, txn_id)
        REFERENCES transactions(user_id, id),

    CHECK (
        (kind IN ('lent', 'repaid_by_me') AND amount_paise > 0)
        OR
        (kind IN ('borrowed', 'repaid_by_them') AND amount_paise < 0)
        OR
        kind = 'adjustment'
    )
);

CREATE TABLE chat_messages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    parsed_json JSONB,
    status TEXT NOT NULL
        CHECK (
            status IN (
                'pending',
                'confirmed',
                'rejected',
                'failed'
            )
        ),
    model TEXT,
    latency_ms INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE merchant_rules (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pattern TEXT NOT NULL,
    category_id BIGINT NOT NULL,
    FOREIGN KEY (user_id, category_id)
        REFERENCES categories(user_id, id),
    UNIQUE (user_id, pattern)
);

CREATE INDEX idx_transactions_user_date
ON transactions (user_id, occurred_at DESC)
WHERE deleted_at IS NULL;

CREATE INDEX idx_transactions_account_date
ON transactions (account_id, occurred_at DESC);

CREATE UNIQUE INDEX idx_transactions_account_rrn
ON transactions (account_id, rrn)
WHERE account_id IS NOT NULL AND rrn IS NOT NULL;

CREATE INDEX idx_ledger_user_person
ON ledger_entries (user_id, person_id, occurred_at DESC)
WHERE deleted_at IS NULL;

CREATE INDEX idx_sessions_user
ON sessions (user_id);

CREATE INDEX idx_mail_log_user_status
ON mail_log (user_id, status);