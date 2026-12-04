-- The sixteenth migration (Plan 16, money from a file): a money document the owner loads from a file the marketplace's cabinet
-- gives (Мегамаркет's «Финансовый отчёт», because its API gives no money), stored and counted as a document the wyo server reads.
-- Money is whole kopecks; a day is YYYY-MM-DD. No column holds a key, a buyer's datum or a file's content.

-- Where a document came from: 'read' — read by the wyo server from the marketplace (every document kept before this migration);
-- 'file' — loaded by the owner from a file, at read_at. contract is the marketplace's words of the contract the document is of
-- (one contract may hold several shops); title and issued are the document's own number and day as the marketplace writes them.
-- Each is empty for a document read. A loaded document's total is the file's own sum of its rows (what the marketplace owes the
-- seller less what the seller owes it), which its control total is compared with; it is never counted again from the rows.
ALTER TABLE money_documents ADD COLUMN source TEXT NOT NULL DEFAULT 'read' CHECK (source IN ('read', 'file'));
ALTER TABLE money_documents ADD COLUMN contract TEXT NOT NULL DEFAULT '';
ALTER TABLE money_documents ADD COLUMN title TEXT NOT NULL DEFAULT '';
ALTER TABLE money_documents ADD COLUMN issued TEXT NOT NULL DEFAULT '';

-- A record's money that a document gave for its whole order and wyo split between the order's records by their prices (split 1);
-- payout_base, the money for the goods the record's payout is worked out from (the payout is it less the amounts kept inside it),
-- NULL when the payout is worked out from the revenue or not at all; from_document 1 for a record a document alone gave (a return
-- the marketplace's API does not give), which goes when its document is removed. Every record kept before this migration is 0,
-- NULL and 0.
ALTER TABLE sales ADD COLUMN split INTEGER NOT NULL DEFAULT 0 CHECK (split IN (0, 1));
ALTER TABLE sales ADD COLUMN payout_base INTEGER;
ALTER TABLE sales ADD COLUMN from_document INTEGER NOT NULL DEFAULT 0 CHECK (from_document IN (0, 1));

-- A charge of a loaded document's order that belongs to no record of a sale: 'no_account' — no account of the marketplace read
-- the order (a shop of the same contract whose key is not in wyo); 'no_sale' — an account read the order but not its sale. Such a
-- row counts in its account's and its marketplace's profit and in no product's. Empty for every other charge.
ALTER TABLE charges ADD COLUMN unmatched TEXT NOT NULL DEFAULT '' CHECK (unmatched IN ('', 'no_account', 'no_sale'));

-- The loaded documents of an account are listed by their source (the records of an order are found by sales_order of 0010).
CREATE INDEX money_documents_source ON money_documents (account_id, source);
