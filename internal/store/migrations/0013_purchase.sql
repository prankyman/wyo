-- The thirteenth migration (Plan 13, «Закупка»): the daily record of each product's stock, the seller's real warehouses that
-- several marketplaces list, the owner's purchase settings and numbers of a product, the units ordered from a supplier, and the
-- advertising statistics the marketplaces give. The wyo server only reads from the marketplaces: nothing here is ever written
-- to a marketplace or sent to a supplier. Money is whole kopecks; times are whole seconds since 1970-01-01 UTC; a day is
-- YYYY-MM-DD in the owner's time zone. No column holds a key, a token or a buyer's datum.

-- The daily record of stock: for one marketplace product of an account and one day, the largest units «Доступно» of the
-- account's places that any reading of the day found (a real warehouse and a group of warehouses counted once), and whether any
-- reading of the day named the product at all. A day of a product without a row, or with named 0, is not known. Kept 61 days.
CREATE TABLE stock_days (
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    product    TEXT    NOT NULL,
    day        TEXT    NOT NULL,
    available  INTEGER NOT NULL,
    named      INTEGER NOT NULL CHECK (named IN (0, 1)),
    PRIMARY KEY (account_id, product, day)
) STRICT;

CREATE INDEX stock_days_day ON stock_days (day);

-- A real warehouse: one physical warehouse of the seller that several marketplaces each list as a warehouse of their own. The
-- owner joins those places into one and gives it a name; its units of a product are counted once, by the largest number.
CREATE TABLE real_warehouses (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

-- The places of a real warehouse: a seller's warehouse of an account, each in at most one real warehouse.
CREATE TABLE real_warehouse_places (
    real_id    INTEGER NOT NULL REFERENCES real_warehouses (id) ON DELETE CASCADE,
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    warehouse  TEXT    NOT NULL,
    PRIMARY KEY (account_id, warehouse)
) STRICT;

CREATE INDEX real_warehouse_places_real ON real_warehouse_places (real_id);

-- The purchase settings of a product, kept against every key of its cost prices (a barcode, or the article of a product
-- without barcodes). A value that is NULL is «по умолчанию»: the registry's setting of the same name counts. not_bought NULL
-- means the product is bought unless the marketplace archived it. source says whether the row was typed or loaded from a file.
CREATE TABLE purchase_settings (
    key_kind    TEXT    NOT NULL CHECK (key_kind IN ('barcode', 'article')),
    key         TEXT    NOT NULL,
    lead_days   INTEGER CHECK (lead_days BETWEEN 0 AND 365),
    cover_days  INTEGER CHECK (cover_days BETWEEN 1 AND 365),
    safety_days INTEGER CHECK (safety_days BETWEEN 0 AND 365),
    pack        INTEGER CHECK (pack BETWEEN 1 AND 100000),
    supplier    TEXT,
    not_bought  INTEGER CHECK (not_bought IN (0, 1)),
    source      TEXT    NOT NULL CHECK (source IN ('typed', 'file')),
    changed_at  INTEGER NOT NULL,
    PRIMARY KEY (key_kind, key)
) STRICT;

-- «На моём складе»: the units of a product in a warehouse no marketplace knows, as the owner typed them on set_on (the owner's
-- day), kept against every key of the product.
CREATE TABLE my_stock (
    key_kind   TEXT    NOT NULL CHECK (key_kind IN ('barcode', 'article')),
    key        TEXT    NOT NULL,
    units      INTEGER NOT NULL CHECK (units >= 0),
    set_on     TEXT    NOT NULL,
    source     TEXT    NOT NULL CHECK (source IN ('typed', 'file')),
    changed_at INTEGER NOT NULL,
    PRIMARY KEY (key_kind, key)
) STRICT;

-- «Заказано у поставщика»: one entry of units ordered from a supplier, kept against one key of the product (its first key when
-- it was written; a product finds every entry of any of its keys), with the day the owner expects it and a note. 'open' entries
-- count in the product's stock position until the owner presses «Пришло» ('arrived', closed_at); a deleted entry is deleted.
CREATE TABLE supplier_orders (
    id          INTEGER PRIMARY KEY,
    key_kind    TEXT    NOT NULL CHECK (key_kind IN ('barcode', 'article')),
    key         TEXT    NOT NULL,
    units       INTEGER NOT NULL CHECK (units >= 1),
    expected_on TEXT    NOT NULL,
    note        TEXT    NOT NULL DEFAULT '',
    state       TEXT    NOT NULL CHECK (state IN ('open', 'arrived')),
    created_at  INTEGER NOT NULL,
    closed_at   INTEGER
) STRICT;

CREATE INDEX supplier_orders_key ON supplier_orders (key_kind, key, state);

-- The advertising statistics of a campaign and, where the marketplace says so, of a product: shows, clicks, additions to the
-- cart, orders (units) and their sum in kopecks, each NULL when the marketplace does not give it, never worked out. day is the
-- day of the numbers, or the first day of the period when the marketplace gives them only for a period (day_to its last day;
-- day_to = day for one day). part names the marketplace's reading the row comes from, source which of the account's keys read it
-- ('account' or 'second'), so that a window read again replaces the rows of its reading and its days only. The money of the
-- advertising is advertising_spend's: nothing here is counted as money.
CREATE TABLE advertising_stats (
    id         INTEGER PRIMARY KEY,
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    part       TEXT    NOT NULL DEFAULT '',
    source     TEXT    NOT NULL CHECK (source IN ('account', 'second')),
    campaign   TEXT    NOT NULL DEFAULT '',
    day        TEXT    NOT NULL,
    day_to     TEXT    NOT NULL,
    product    TEXT    NOT NULL DEFAULT '',
    card       TEXT    NOT NULL DEFAULT '',
    size       TEXT    NOT NULL DEFAULT '',
    barcode    TEXT    NOT NULL DEFAULT '',
    article    TEXT    NOT NULL DEFAULT '',
    shows      INTEGER,
    clicks     INTEGER,
    to_cart    INTEGER,
    orders     INTEGER,
    order_sum  INTEGER,
    currency   TEXT    NOT NULL DEFAULT '',
    read_at    INTEGER NOT NULL,
    CHECK (day_to >= day)
) STRICT;

CREATE INDEX advertising_stats_day ON advertising_stats (day, day_to);
CREATE INDEX advertising_stats_account ON advertising_stats (account_id, part, day);
