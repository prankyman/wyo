-- The eleventh migration (Plan 11, money): the marketplaces' money documents as the wyo server read them — weekly reports, the
-- accruals of a day, reports of a span of days, as each marketplace keeps its account — with their charges, the
-- control totals the marketplaces give for periods, and the names a marketplace gives its kinds of charge. The wyo server only
-- reads them: nothing here is ever written to a marketplace. Money is whole kopecks, never a floating-point number; times are
-- whole seconds since 1970-01-01 UTC; a day is YYYY-MM-DD. No column holds a key or a buyer's datum.

-- One money document of an account: number is the marketplace's own number of it (a report's number, a day, a span of days),
-- from_day and to_day the days it covers (both included). version is what the marketplace's list said of
-- it when it was read (a document whose list changes is read again). control is the control total the marketplace gives for the
-- document (the total to be paid that a report states), NULL when it gives none; total is the wyo server's own sum of the document's rows:
-- the payouts of its counted sales less its charges beyond them. A document read again replaces its rows whole.
CREATE TABLE money_documents (
    id         INTEGER PRIMARY KEY,
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number     TEXT    NOT NULL,
    from_day   TEXT    NOT NULL,
    to_day     TEXT    NOT NULL,
    version    TEXT    NOT NULL DEFAULT '',
    control    INTEGER,
    total      INTEGER NOT NULL,
    read_at    INTEGER NOT NULL,
    UNIQUE (account_id, number)
) STRICT;

-- One charge of a money document. role says how it counts: 'inside' — inside the payout of its sale (sale_id), shown under
-- «Удержано маркетплейсом» and never subtracted again; 'beyond' — beyond every payout (delivery, storage, a fine, a
-- subscription), subtracted from the profit; 'shown' — only shown in its sale's details. kind is the marketplace's own word for
-- it, charge_group the wyo server's kind (commission, delivery, storage, acceptance, fines, loyalty, deductions, other). amount
-- is positive for what the marketplace keeps and negative for what it adds. day is the day the document gives it. The order's
-- and the product's numbers are kept as the document gives them, each empty when not given: a charge without any of the
-- product's numbers is a charge without a product, counted in the marketplace's profit and in no product's.
CREATE TABLE charges (
    id           INTEGER PRIMARY KEY,
    document_id  INTEGER NOT NULL REFERENCES money_documents (id) ON DELETE CASCADE,
    account_id   INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    sale_id      INTEGER REFERENCES sales (id) ON DELETE SET NULL,
    role         TEXT    NOT NULL CHECK (role IN ('inside', 'beyond', 'shown')),
    kind         TEXT    NOT NULL,
    charge_group TEXT    NOT NULL,
    amount       INTEGER NOT NULL,
    day          TEXT    NOT NULL,
    order_number TEXT    NOT NULL DEFAULT '',
    product      TEXT    NOT NULL DEFAULT '',
    card         TEXT    NOT NULL DEFAULT '',
    size         TEXT    NOT NULL DEFAULT '',
    barcode      TEXT    NOT NULL DEFAULT '',
    article      TEXT    NOT NULL DEFAULT '',
    currency     TEXT    NOT NULL
) STRICT;

-- A period's charges are counted by their day; a document's and a sale's are found by them.
CREATE INDEX charges_day ON charges (day);
CREATE INDEX charges_document ON charges (document_id);
CREATE INDEX charges_sale ON charges (sale_id);

-- A control total a marketplace gives for a period apart from its documents (a balance of a month),
-- compared with the wyo server's sum of the documents of those days.
CREATE TABLE money_controls (
    account_id INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    from_day   TEXT    NOT NULL,
    to_day     TEXT    NOT NULL,
    control    INTEGER NOT NULL,
    read_at    INTEGER NOT NULL,
    PRIMARY KEY (account_id, from_day, to_day)
) STRICT;

-- The marketplace's own name and description of a kind of charge its documents name only by a number (the types of accruals).
CREATE TABLE marketplace_names (
    account_id  INTEGER NOT NULL REFERENCES marketplace_accounts (id) ON DELETE CASCADE,
    number      TEXT    NOT NULL,
    name        TEXT    NOT NULL,
    description TEXT    NOT NULL DEFAULT '',
    read_at     INTEGER NOT NULL,
    PRIMARY KEY (account_id, number)
) STRICT;

-- The document whose money made a record final (NULL while its amounts are the quick ones, as for every record kept before this
-- migration), and the document's own word of a row the wyo server lists and does not count, because the marketplace does not
-- document its meaning (empty for every other record). A final record's amounts inside its payout are the rows of charges
-- with its sale_id.
ALTER TABLE sales ADD COLUMN document_id INTEGER REFERENCES money_documents (id) ON DELETE SET NULL;
ALTER TABLE sales ADD COLUMN row_kind TEXT NOT NULL DEFAULT '';

-- The wyo server's kind of a quick amount a marketplace keeps of a record; empty for every amount kept before this migration,
-- which the screens show under «Прочее» until the record is read again.
ALTER TABLE sale_charges ADD COLUMN charge_group TEXT NOT NULL DEFAULT '';
