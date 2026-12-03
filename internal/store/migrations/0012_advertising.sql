-- The twelfth migration (Plan 12, advertising): the advertising campaigns of an account and what a marketplace charged for them,
-- per campaign and day and, where the marketplace says so, per product; an account's optional second key; and the records whose
-- marketplace gave only their day. The wyo server only reads advertising: nothing here is ever written to a marketplace. Money is
-- whole kopecks, never a floating-point number; times are whole seconds since 1970-01-01 UTC; a day is YYYY-MM-DD. No column holds a
-- key, a token or a buyer's datum.

-- One advertising campaign of an account: number is the marketplace's own number of it, name its name and kind its kind, each in
-- the marketplace's own words, empty when not given.
CREATE TABLE advertising_campaigns (
    id         INTEGER PRIMARY KEY,
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number     TEXT    NOT NULL,
    name       TEXT    NOT NULL DEFAULT '',
    kind       TEXT    NOT NULL DEFAULT '',
    read_at    INTEGER NOT NULL,
    UNIQUE (account_id, number)
) STRICT;

-- One amount of advertising spend. role says what it is: 'billed' — what the marketplace charged for a campaign on a day, the
-- money; 'attributed' — the part of it the marketplace ties to one product (or one order), which only says whose profit carries
-- it and never adds money. campaign is the campaign's number, empty when the marketplace names none. The order's and the
-- product's numbers are kept as the marketplace gives them, each empty when not given. amount is in kopecks, bonus the part of
-- it paid by the marketplace's bonuses where the marketplace says so. source says which of the account's keys read it: 'account'
-- — the account's own key, 'second' — the account's second key (a marketplace's separate advertising cabinet). part names the
-- marketplace's reading the row comes from (empty when the role has one), so that a window read again replaces the rows of its
-- role, its readings and its days only.
CREATE TABLE advertising_spend (
    id           INTEGER PRIMARY KEY,
    account_id   INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    role         TEXT    NOT NULL CHECK (role IN ('billed', 'attributed')),
    part         TEXT    NOT NULL DEFAULT '',
    source       TEXT    NOT NULL CHECK (source IN ('account', 'second')),
    campaign     TEXT    NOT NULL DEFAULT '',
    day          TEXT    NOT NULL,
    order_number TEXT    NOT NULL DEFAULT '',
    product      TEXT    NOT NULL DEFAULT '',
    card         TEXT    NOT NULL DEFAULT '',
    size         TEXT    NOT NULL DEFAULT '',
    barcode      TEXT    NOT NULL DEFAULT '',
    article      TEXT    NOT NULL DEFAULT '',
    amount       INTEGER NOT NULL,
    bonus        INTEGER NOT NULL DEFAULT 0,
    currency     TEXT    NOT NULL,
    read_at      INTEGER NOT NULL
) STRICT;

-- A period's spend is counted by its day; a window read again is replaced by the account's role and days.
CREATE INDEX advertising_spend_day ON advertising_spend (day);
CREATE INDEX advertising_spend_account ON advertising_spend (account_id, role, part, day);

-- An account's optional second key (a marketplace's separate advertising cabinet with a key of its own): secret_name names the
-- key in secrets, shown is its field that is not secret (a client's number), shown in full, last4 the last four characters of its
-- secret field, the only part of it ever shown. state is 'checked' or 'refused'; the last check's moment and, when refused, the
-- marketplace's code, status and words. The key itself is kept only by the secret store, sealed; a token got with it is kept in
-- memory only, never here.
CREATE TABLE account_second_keys (
    account_id          INTEGER PRIMARY KEY REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    secret_name         TEXT    NOT NULL,
    shown               TEXT    NOT NULL DEFAULT '',
    last4               TEXT    NOT NULL,
    state               TEXT    NOT NULL CHECK (state IN ('checked', 'refused')),
    last_check_at       INTEGER NOT NULL,
    last_refusal_code   TEXT    NOT NULL DEFAULT '',
    last_refusal_status INTEGER NOT NULL DEFAULT 0,
    last_refusal_text   TEXT    NOT NULL DEFAULT '',
    saved_at            INTEGER NOT NULL
) STRICT;

-- A record whose marketplace gave only its day, not its moment: it keeps that day in every time zone the owner chooses, because
-- the marketplace does not say at which hour of the day it counted it. A record read before this migration is taken as one
-- with its moment.
ALTER TABLE sales ADD COLUMN day_only INTEGER NOT NULL DEFAULT 0 CHECK (day_only IN (0, 1));

-- The part of a charge of a money document that the marketplace paid with its bonuses, where the document says so (an advertising
-- sheet's bonuses); 0 for every charge read before.
ALTER TABLE charges ADD COLUMN bonus INTEGER NOT NULL DEFAULT 0;

-- The marketplace's number and name of the advertising campaign a charge of a money document paid for, where the document names
-- one (Яндекс Маркет's sheets of advertising); empty for every other charge and every charge read before.
ALTER TABLE charges ADD COLUMN campaign TEXT NOT NULL DEFAULT '';
ALTER TABLE charges ADD COLUMN campaign_name TEXT NOT NULL DEFAULT '';
