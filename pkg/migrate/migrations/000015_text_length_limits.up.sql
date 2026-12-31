-- Length limits for stored text, matching the `max=` tags on the API requests.
-- No USING clause on purpose: an explicit cast to VARCHAR(n) silently truncates, while the
-- implicit one fails the migration if an existing value is over its limit.
ALTER TABLE stackvest.portfolios
    ALTER COLUMN name        TYPE VARCHAR(200),
    ALTER COLUMN description TYPE VARCHAR(500);

ALTER TABLE stackvest.portfolio_positions
    ALTER COLUMN symbol TYPE VARCHAR(20),
    ALTER COLUMN name   TYPE VARCHAR(200);

ALTER TABLE stackvest.portfolio_transactions
    ALTER COLUMN symbol TYPE VARCHAR(20),
    ALTER COLUMN name   TYPE VARCHAR(200),
    ALTER COLUMN note   TYPE VARCHAR(500);

ALTER TABLE stackvest.watchlists
    ALTER COLUMN symbol   TYPE VARCHAR(20),
    ALTER COLUMN name     TYPE VARCHAR(200),
    ALTER COLUMN type     TYPE VARCHAR(50),
    ALTER COLUMN category TYPE VARCHAR(50)[];

ALTER TABLE stackvest.goals
    ALTER COLUMN name     TYPE VARCHAR(100),
    ALTER COLUMN currency TYPE VARCHAR(10);
