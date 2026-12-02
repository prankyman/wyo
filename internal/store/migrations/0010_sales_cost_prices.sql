-- The tenth migration (Plan 10, sales and money): the marketplaces' sales, returns and refusals before receipt as the wyo
-- server read them, the amounts the marketplaces keep of them, the owner's cost price of each product, and the prices of
-- order lines. The wyo server only reads them from the marketplaces: nothing here is ever written to a marketplace. Money
-- is whole kopecks (hundredths of the currency's unit), never a floating-point number, and NULL where the marketplace does
-- not give it, never worked out from the other amounts. Times are whole seconds since 1970-01-01 UTC, as everywhere. No
-- column holds a key or a buyer's datum.

-- One record of an account's sales: kind 'sale' (units that reached the buyer), 'return' (units a buyer gave back after
-- receiving them; its amounts are what it takes back, as positive numbers) or 'refusal' (an order refused before receipt,
-- which never was a sale). number is the marketplace's own number of the record. The product is kept as the record
-- names it: product and card are the marketplace's numbers, size, barcode, article and name its words, each empty when
-- not given. at is the record's moment (the moment the wyo server first read it when the marketplace gives none) and day
-- that moment's day in the installation's time zone, YYYY-MM-DD. revenue «выручка», payout «выплата» (worked out by the
-- wyo server when payout_worked_out is 1) and buyer_price, what the buyer paid, are for the record's units. final is 0
-- while the amounts are the marketplace's quick ones («предварительно») and 1 once a financial report replaced them.
-- waiting marks a record the marketplace has not finished (a return whose money has not gone back yet): listed, counted
-- nowhere. test marks a record of a test order, counted in no total.
CREATE TABLE sales (
    id                INTEGER PRIMARY KEY,
    account_id        INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number            TEXT    NOT NULL,
    kind              TEXT    NOT NULL CHECK (kind IN ('sale', 'return', 'refusal')),
    order_number      TEXT    NOT NULL DEFAULT '',
    product           TEXT    NOT NULL DEFAULT '',
    card              TEXT    NOT NULL DEFAULT '',
    size              TEXT    NOT NULL DEFAULT '',
    barcode           TEXT    NOT NULL DEFAULT '',
    article           TEXT    NOT NULL DEFAULT '',
    name              TEXT    NOT NULL DEFAULT '',
    units             INTEGER NOT NULL CHECK (units >= 0),
    at                INTEGER NOT NULL,
    day               TEXT    NOT NULL,
    revenue           INTEGER,
    payout            INTEGER,
    payout_worked_out INTEGER NOT NULL DEFAULT 0 CHECK (payout_worked_out IN (0, 1)),
    buyer_price       INTEGER,
    currency          TEXT    NOT NULL,
    status            TEXT    NOT NULL DEFAULT '',
    final             INTEGER NOT NULL DEFAULT 0 CHECK (final IN (0, 1)),
    waiting           INTEGER NOT NULL DEFAULT 0 CHECK (waiting IN (0, 1)),
    test              INTEGER NOT NULL DEFAULT 0 CHECK (test IN (0, 1)),
    read_at           INTEGER NOT NULL,
    UNIQUE (account_id, number)
) STRICT;

-- A period's records are counted by their day; an order's records are found by its number.
CREATE INDEX sales_day ON sales (day);
CREATE INDEX sales_order ON sales (account_id, order_number);

-- The amounts of a record in the marketplace's own words, in the order the marketplace gave them: counted 1 for a charge
-- the marketplace keeps of the record, 0 for an amount that is only shown (a return's refunded sum).
CREATE TABLE sale_charges (
    sale_id INTEGER NOT NULL REFERENCES sales (id) ON DELETE CASCADE,
    line    INTEGER NOT NULL CHECK (line >= 1),
    kind    TEXT    NOT NULL,
    amount  INTEGER NOT NULL,
    counted INTEGER NOT NULL CHECK (counted IN (0, 1)),
    PRIMARY KEY (sale_id, line)
) STRICT;

-- The owner's cost price of one unit of a product, from the day it starts on (YYYY-MM-DD). It is kept against every
-- barcode of the product (key_kind 'barcode'), or against its article (key_kind 'article', lower-case, without the spaces
-- around it) when the product has no barcode, so that a marketplace product that later joins the product by a shared
-- barcode has its price at once. source says whether it was typed or loaded from a file.
CREATE TABLE cost_prices (
    key_kind   TEXT    NOT NULL CHECK (key_kind IN ('barcode', 'article')),
    key        TEXT    NOT NULL,
    starts_on  TEXT    NOT NULL,
    price      INTEGER NOT NULL CHECK (price >= 0),
    source     TEXT    NOT NULL CHECK (source IN ('typed', 'file')),
    changed_at INTEGER NOT NULL,
    PRIMARY KEY (key_kind, key, starts_on)
) STRICT;

-- The prices of one unit of an order line: «Цена для покупателя» and «Ваша цена», in kopecks of the currency, each NULL
-- when the marketplace's reading does not give it, as for every line kept before this migration.
ALTER TABLE order_lines ADD COLUMN buyer_price INTEGER;
ALTER TABLE order_lines ADD COLUMN seller_price INTEGER;
ALTER TABLE order_lines ADD COLUMN currency TEXT NOT NULL DEFAULT '';

-- The sales records a notification names (a return the marketplace told about), separated by spaces, in the adapter's own
-- form; empty for every notification kept before this migration.
ALTER TABLE marketplace_notifications ADD COLUMN sales TEXT NOT NULL DEFAULT '';
