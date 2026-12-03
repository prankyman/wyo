-- The fourteenth migration (Plan 14, the goods on their way to the marketplaces' own warehouses): the seller's deliveries to a
-- marketplace's own warehouse with the units of each, and the units on the way that a marketplace gives as numbers of its stock.
-- The wyo server only reads them: no delivery is ever created, changed or cancelled at a marketplace. Times are whole seconds since
-- 1970-01-01 UTC; a day is YYYY-MM-DD as the marketplace gives it. No column holds a key or a buyer's datum.

-- One delivery of an account as its last reading gave it: number is the marketplace's number of it in its API (by which it is read
-- again), cabinet the number the marketplace's cabinet shows, state the marketplace's state in its own words, counts the stage the
-- adapter read in that state — 'on_the_way' (the goods left the seller and are not all accepted), 'planned' (not sent yet: shown,
-- never counted, because the units are still in the seller's own stock) or 'nothing' —; the warehouse it goes to (its number, empty
-- when not given, and its name), its planned day (empty when not given), the marketplace's mark of its last change, when a reading
-- first found it on its way (NULL while none did) and when the row last changed. A delivery the last reading did not give is
-- deleted with its units: it was accepted, cancelled or is no longer the seller's.
CREATE TABLE deliveries (
    id             INTEGER PRIMARY KEY,
    account_id     INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number         TEXT    NOT NULL,
    cabinet        TEXT    NOT NULL DEFAULT '',
    state          TEXT    NOT NULL,
    counts         TEXT    NOT NULL CHECK (counts IN ('on_the_way', 'planned', 'nothing')),
    warehouse      TEXT    NOT NULL DEFAULT '',
    warehouse_name TEXT    NOT NULL DEFAULT '',
    planned_day    TEXT    NOT NULL DEFAULT '',
    updated        TEXT    NOT NULL DEFAULT '',
    on_the_way_at  INTEGER,
    read_at        INTEGER NOT NULL,
    UNIQUE (account_id, number)
) STRICT;

-- A delivery's units of one product: the marketplace's numbers of the product as its answer gave them (product — the catalogue's
-- number of it, when the adapter found the product there —, card, size, barcode, article, each empty when not given), the units
-- planned and the units the marketplace has not accepted yet.
CREATE TABLE delivery_units (
    delivery_id INTEGER NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    line        INTEGER NOT NULL,
    product     TEXT    NOT NULL DEFAULT '',
    card        TEXT    NOT NULL DEFAULT '',
    size        TEXT    NOT NULL DEFAULT '',
    barcode     TEXT    NOT NULL DEFAULT '',
    article     TEXT    NOT NULL DEFAULT '',
    planned     INTEGER NOT NULL CHECK (planned >= 0),
    remaining   INTEGER NOT NULL CHECK (remaining >= 0),
    PRIMARY KEY (delivery_id, line)
) STRICT;

-- The units on the way to a warehouse of the marketplace's own (on_the_way) and of its deliveries not sent yet (planned), where a
-- marketplace gives them as numbers of its stock; NULL where it does not give them, never worked out.
ALTER TABLE marketplace_stock ADD COLUMN on_the_way INTEGER;
ALTER TABLE marketplace_stock ADD COLUMN planned INTEGER;
