-- The fifteenth migration (Plan 15, Мегамаркет): a warehouse of the seller's that the marketplace gives no list of, learned from
-- the orders that name it, and the shops buyers collect orders from. from_order is the moment of the first order that named it, in whole seconds since 1970-01-01 UTC; it is
-- NULL for every warehouse a marketplace lists. The reading of the listed warehouses deletes only those, so a learned warehouse is
-- kept, and a list that later names it makes it a listed one. No column holds a key or a buyer's datum.
ALTER TABLE marketplace_warehouses ADD COLUMN from_order INTEGER;

-- A shop the seller switched off in the marketplace's cabinet (inactive 1), and the shop's address as the marketplace gives it
-- (empty when it gives none). Every shop kept before this migration is active and has no address.
ALTER TABLE marketplace_shops ADD COLUMN inactive INTEGER NOT NULL DEFAULT 0 CHECK (inactive IN (0, 1));
ALTER TABLE marketplace_shops ADD COLUMN address TEXT NOT NULL DEFAULT '';

-- The marketplace's own words of the account's last refusal (Мегамаркет's message of a 403, for one), shown on the account's
-- card beside the refusal's text; empty when the refusal gave none.
ALTER TABLE marketplace_accounts ADD COLUMN last_refusal_words TEXT NOT NULL DEFAULT '';

-- The marketplace's own code of a product card's state that the owner must see (Мегамаркет's BLOCKED, «карточка
-- заблокирована»); empty for a card on sale.
ALTER TABLE marketplace_products ADD COLUMN state TEXT NOT NULL DEFAULT '';

-- A place whose stock the marketplace refused at its last reading (not_given 1; a shop's location whose stock Мегамаркет does
-- not give): read_at is then the moment of the refusal, and the place holds no row, never 0. A good reading sets it back to 0.
ALTER TABLE marketplace_stock_reads ADD COLUMN not_given INTEGER NOT NULL DEFAULT 0 CHECK (not_given IN (0, 1));

-- The connector's schemes dbs (the seller delivers the order itself, or through a delivery service it chose) and pickup (the buyer
-- collects it from the seller's shop) join the names an order's scheme_name may hold; both are packed by the seller, so their
-- scheme stays 'fbs'. SQLite cannot change a CHECK, and the orders table cannot be made again: dropping it with the foreign keys
-- on would first delete the rows that name its orders («delete with the order»). So the column is made again within the table:
-- a new column with the wider check takes every value, the old one is dropped (a column whose only constraint is its own CHECK
-- may be, https://www.sqlite.org/lang_altertable.html, «ALTER TABLE DROP COLUMN»), and the new one takes the old name. Every
-- name kept before this migration stays as it was.
ALTER TABLE orders ADD COLUMN scheme_name_wider TEXT NOT NULL DEFAULT ''
    CHECK (scheme_name_wider IN ('', 'express', 'fby', 'dbs', 'pickup'));
UPDATE orders SET scheme_name_wider = scheme_name;
ALTER TABLE orders DROP COLUMN scheme_name;
ALTER TABLE orders RENAME COLUMN scheme_name_wider TO scheme_name;
