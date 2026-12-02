-- The ninth migration (Plan 9, stock): the marketplace products of each account, the warehouses the marketplaces run
-- themselves, and the stock of every warehouse, as the wyo server last read them. The wyo server only reads them:
-- nothing here is ever written to a marketplace. Times are whole seconds since 1970-01-01 UTC, as everywhere. No column
-- holds a key or a buyer's datum.

-- One marketplace product of an account: the thing the marketplace keeps one stock number for. number is the one its
-- stock is kept by, card the marketplace's other number of it (its card's, its SKU's), barcodes are separated by
-- spaces. A product the last whole reading of the catalogue did not name is deleted with its stock.
CREATE TABLE marketplace_products (
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number     TEXT    NOT NULL,
    card       TEXT    NOT NULL DEFAULT '',
    article    TEXT    NOT NULL DEFAULT '',
    name       TEXT    NOT NULL DEFAULT '',
    size       TEXT    NOT NULL DEFAULT '',
    barcodes   TEXT    NOT NULL DEFAULT '',
    archived   INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0, 1)),
    read_at    INTEGER NOT NULL,
    PRIMARY KEY (account_id, number)
) STRICT;

-- An order line is named from the product of its card or its number.
CREATE INDEX marketplace_products_card ON marketplace_products (account_id, card);

-- A warehouse the marketplace runs itself and ships from, with the number and the name the marketplace gives it. Kept
-- apart from marketplace_warehouses, the seller's warehouses at the marketplace, so that the reading of those never
-- touches these.
CREATE TABLE marketplace_own_warehouses (
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number     TEXT    NOT NULL,
    name       TEXT    NOT NULL,
    read_at    INTEGER NOT NULL,
    PRIMARY KEY (account_id, number)
) STRICT;

-- One product's numbers in one warehouse: own 1 for a warehouse the marketplace runs itself, 0 for one of the seller's
-- warehouses at the marketplace. Each number is NULL when the marketplace does not give it there, never worked out from
-- the others: available «Доступно», reserved «В резерве», total «Всего», to_buyers «Едет к покупателям», from_buyers
-- «Едет обратно»; other holds further kinds in the marketplace's own words, as JSON {"word": number}. A product the
-- marketplace's answer leaves out has no row.
CREATE TABLE marketplace_stock (
    account_id  INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    own         INTEGER NOT NULL CHECK (own IN (0, 1)),
    warehouse   TEXT    NOT NULL,
    product     TEXT    NOT NULL,
    available   INTEGER,
    reserved    INTEGER,
    total       INTEGER,
    to_buyers   INTEGER,
    from_buyers INTEGER,
    other       TEXT    NOT NULL DEFAULT '{}',
    read_at     INTEGER NOT NULL,
    PRIMARY KEY (account_id, own, warehouse, product)
) STRICT;

-- When each warehouse's stock was last read, whatever the answer held (an empty answer is an answer too): a warehouse
-- without a row is not read yet.
CREATE TABLE marketplace_stock_reads (
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    own        INTEGER NOT NULL CHECK (own IN (0, 1)),
    warehouse  TEXT    NOT NULL,
    read_at    INTEGER NOT NULL,
    PRIMARY KEY (account_id, own, warehouse)
) STRICT;

-- The group of warehouses a seller's warehouse belongs to (the warehouses of one group sell from one shared stock), its
-- name, and the shop whose stock reading reads the warehouse; all three empty for a warehouse in no group, which every
-- warehouse kept before this migration is.
ALTER TABLE marketplace_warehouses ADD COLUMN group_number TEXT NOT NULL DEFAULT '';
ALTER TABLE marketplace_warehouses ADD COLUMN group_name TEXT NOT NULL DEFAULT '';
ALTER TABLE marketplace_warehouses ADD COLUMN shop TEXT NOT NULL DEFAULT '';
