ALTER TABLE stackvest.portfolios
    ALTER COLUMN name        TYPE TEXT,
    ALTER COLUMN description TYPE TEXT;

ALTER TABLE stackvest.portfolio_positions
    ALTER COLUMN symbol TYPE TEXT,
    ALTER COLUMN name   TYPE TEXT;

ALTER TABLE stackvest.portfolio_transactions
    ALTER COLUMN symbol TYPE TEXT,
    ALTER COLUMN name   TYPE TEXT,
    ALTER COLUMN note   TYPE TEXT;

ALTER TABLE stackvest.watchlists
    ALTER COLUMN symbol   TYPE TEXT,
    ALTER COLUMN name     TYPE TEXT,
    ALTER COLUMN type     TYPE TEXT,
    ALTER COLUMN category TYPE TEXT[];

ALTER TABLE stackvest.goals
    ALTER COLUMN name     TYPE TEXT,
    ALTER COLUMN currency TYPE TEXT;
