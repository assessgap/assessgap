-- Transforms raw_* tables (loaded by ingest.Load) into the typed tables the engine reads.
-- Run by "assessgap db build" / "db sync". Idempotent: drops and rebuilds.
-- Socrata numbers arrive as text, often with ".0" suffixes, so cast via REAL.

PRAGMA foreign_keys = OFF;

-- ---------------------------------------------------------------- parcels
DROP TABLE IF EXISTS parcel;
CREATE TABLE parcel (
  pin            TEXT PRIMARY KEY,
  class          TEXT,
  township_code  TEXT,
  township_name  TEXT,
  nbhd           TEXT,          -- assessor neighborhood code (5 digits: township + nbhd)
  tax_code       TEXT,
  municipality   TEXT,
  lat            REAL,
  lon            REAL,
  address        TEXT,
  city           TEXT,
  zip            TEXT,
  -- A condo's unit from its owner's mailing address, when that address is
  -- the property's own plus a unit (filled by ingest.Units after this
  -- script); NULL otherwise. A unit in the property address stays there.
  unit           TEXT
) WITHOUT ROWID;

INSERT INTO parcel (pin, class, township_code, township_name, nbhd, tax_code, municipality, lat, lon, address, city, zip)
SELECT u.pin, u.class, u.township_code, u.township_name, u.nbhd_code, u.tax_code,
       u.tax_municipality_name, CAST(u.lat AS REAL), CAST(u.lon AS REAL),
       a.prop_address_full, a.prop_address_city_name, a.prop_address_zipcode_1
FROM raw_parcel_universe u
LEFT JOIN (
  SELECT pin, prop_address_full, prop_address_city_name, prop_address_zipcode_1,
         ROW_NUMBER() OVER (PARTITION BY pin ORDER BY CAST(year AS REAL) DESC) rn
  FROM raw_addresses
) a ON a.pin = u.pin AND a.rn = 1;

-- ---------------------------------------------------------------- assessed values
DROP TABLE IF EXISTS assessment;
CREATE TABLE assessment (
  pin        TEXT NOT NULL,
  year       INTEGER NOT NULL,
  class      TEXT,
  nbhd       TEXT,
  mailed     REAL,   -- Assessor first-pass total AV
  certified  REAL,   -- Assessor certified total AV (after Assessor appeals)
  board      REAL,   -- Board of Review final total AV
  -- The same three stages split into building (improvement) and land AV.
  -- The Assessor values land separately, at a per-sq-ft rate per neighborhood.
  mailed_bldg     REAL,
  mailed_land     REAL,
  certified_bldg  REAL,
  certified_land  REAL,
  board_bldg      REAL,
  board_land      REAL,
  PRIMARY KEY (pin, year)
) WITHOUT ROWID;

INSERT OR REPLACE INTO assessment
SELECT pin, CAST(CAST(year AS REAL) AS INTEGER), class, nbhd,
       CAST(mailed_tot AS REAL), CAST(certified_tot AS REAL), CAST(board_tot AS REAL),
       CAST(mailed_bldg AS REAL), CAST(mailed_land AS REAL),
       CAST(certified_bldg AS REAL), CAST(certified_land AS REAL),
       CAST(board_bldg AS REAL), CAST(board_land AS REAL)
FROM raw_assessed_values;

-- ---------------------------------------------------------------- residential characteristics
-- One row per PIN for the latest year. Multi-card PINs: sum building SF across cards,
-- take descriptive attributes from card 1, and flag them.
DROP TABLE IF EXISTS res_char;
CREATE TABLE res_char (
  pin         TEXT PRIMARY KEY,
  year        INTEGER,
  class       TEXT,
  bldg_sf     REAL,
  land_sf     REAL,
  yrblt       INTEGER,
  beds        INTEGER,
  fbath       INTEGER,
  hbath       INTEGER,
  rooms       INTEGER,
  apts        TEXT,
  type_resd   TEXT,
  ext_wall    TEXT,
  bsmt        TEXT,
  bsmt_fin    TEXT,
  garage      TEXT,
  air         TEXT,
  frpl        INTEGER,
  cnst_qlty   TEXT,
  repair_cnd  TEXT,
  num_cards   INTEGER
) WITHOUT ROWID;

-- Only records from 2025 on, where the download started until 2026-12-02: a PIN
-- whose newest record is older (2,072 of them, mostly retired PINs) stays
-- without characteristics rather than showing stale ones.
WITH latest AS (
  SELECT pin, MAX(CAST(year AS REAL)) y FROM raw_res_chars WHERE CAST(year AS REAL) >= 2025 GROUP BY pin
), cards AS (
  SELECT r.* FROM raw_res_chars r JOIN latest l ON l.pin = r.pin AND CAST(r.year AS REAL) = l.y
), agg AS (
  SELECT pin, SUM(CAST(char_bldg_sf AS REAL)) bldg_sf, COUNT(*) n FROM cards GROUP BY pin
), card1 AS (
  SELECT *, ROW_NUMBER() OVER (PARTITION BY pin ORDER BY CAST(card AS REAL)) rn FROM cards
)
INSERT INTO res_char
SELECT c.pin, CAST(CAST(c.year AS REAL) AS INTEGER), c.class, a.bldg_sf,
       CAST(c.char_land_sf AS REAL), CAST(CAST(c.char_yrblt AS REAL) AS INTEGER),
       CAST(CAST(c.char_beds AS REAL) AS INTEGER), CAST(CAST(c.char_fbath AS REAL) AS INTEGER),
       CAST(CAST(c.char_hbath AS REAL) AS INTEGER), CAST(CAST(c.char_rooms AS REAL) AS INTEGER),
       c.char_apts, c.char_type_resd, c.char_ext_wall, c.char_bsmt, c.char_bsmt_fin,
       c.char_gar1_size, c.char_air, CAST(CAST(c.char_frpl AS REAL) AS INTEGER),
       c.char_cnst_qlty, c.char_repair_cnd, a.n
FROM card1 c JOIN agg a ON a.pin = c.pin
WHERE c.rn = 1;

-- Every published year's records, one row per PIN and year, built the same way
-- (multi-card sum, card 1 attributes). The website reads only res_char, the
-- latest; `assessgap backtest` scores each tax year on that year's records, so
-- a characteristic corrected after an appeal doesn't leak back into it
-- (docs/dev/2026-12-02-tune2.md). Not shipped to the server (ops/deploy/sync-data.sh).
-- res_char is exactly the latest year's rows of this table from 2025 on; a test checks it.
DROP TABLE IF EXISTS res_char_year;
CREATE TABLE res_char_year (
  pin         TEXT,
  year        INTEGER,
  class       TEXT,
  bldg_sf     REAL,
  land_sf     REAL,
  yrblt       INTEGER,
  beds        INTEGER,
  fbath       INTEGER,
  hbath       INTEGER,
  rooms       INTEGER,
  apts        TEXT,
  type_resd   TEXT,
  ext_wall    TEXT,
  bsmt        TEXT,
  bsmt_fin    TEXT,
  garage      TEXT,
  air         TEXT,
  frpl        INTEGER,
  cnst_qlty   TEXT,
  repair_cnd  TEXT,
  num_cards   INTEGER,
  PRIMARY KEY (pin, year)
) WITHOUT ROWID;

WITH agg AS (
  SELECT pin, CAST(year AS REAL) y, SUM(CAST(char_bldg_sf AS REAL)) bldg_sf, COUNT(*) n
  FROM raw_res_chars GROUP BY pin, CAST(year AS REAL)
), card1 AS (
  SELECT *, ROW_NUMBER() OVER (PARTITION BY pin, CAST(year AS REAL) ORDER BY CAST(card AS REAL)) rn FROM raw_res_chars
)
INSERT INTO res_char_year
SELECT c.pin, CAST(CAST(c.year AS REAL) AS INTEGER), c.class, a.bldg_sf,
       CAST(c.char_land_sf AS REAL), CAST(CAST(c.char_yrblt AS REAL) AS INTEGER),
       CAST(CAST(c.char_beds AS REAL) AS INTEGER), CAST(CAST(c.char_fbath AS REAL) AS INTEGER),
       CAST(CAST(c.char_hbath AS REAL) AS INTEGER), CAST(CAST(c.char_rooms AS REAL) AS INTEGER),
       c.char_apts, c.char_type_resd, c.char_ext_wall, c.char_bsmt, c.char_bsmt_fin,
       c.char_gar1_size, c.char_air, CAST(CAST(c.char_frpl AS REAL) AS INTEGER),
       c.char_cnst_qlty, c.char_repair_cnd, a.n
FROM card1 c JOIN agg a ON a.pin = c.pin AND a.y = CAST(c.year AS REAL)
WHERE c.rn = 1;

-- ---------------------------------------------------------------- condo characteristics
DROP TABLE IF EXISTS condo_char;
CREATE TABLE condo_char (
  pin          TEXT PRIMARY KEY,
  year         INTEGER,
  pin10        TEXT,      -- building key (first 10 digits)
  unit_sf      REAL,
  bldg_sf      REAL,
  beds         INTEGER,
  fbath        INTEGER,
  yrblt        INTEGER,
  is_parking   INTEGER,
  is_common    INTEGER,
  proration    REAL
) WITHOUT ROWID;

INSERT INTO condo_char
SELECT pin, y, pin10, unit_sf, bldg_sf, beds, fbath, yrblt, is_parking, is_common, proration FROM (
  SELECT pin, CAST(CAST(year AS REAL) AS INTEGER) y, pin10,
         CAST(char_unit_sf AS REAL) unit_sf, CAST(char_building_sf AS REAL) bldg_sf,
         CAST(CAST(char_bedrooms AS REAL) AS INTEGER) beds, CAST(CAST(char_full_baths AS REAL) AS INTEGER) fbath,
         CAST(CAST(char_yrblt AS REAL) AS INTEGER) yrblt,
         (is_parking_space = 'true') is_parking, (is_common_area = 'true') is_common,
         CAST(tieback_proration_rate AS REAL) proration,
         ROW_NUMBER() OVER (PARTITION BY pin ORDER BY CAST(year AS REAL) DESC, CAST(card AS REAL)) rn
  FROM raw_condo_chars
) WHERE rn = 1;

-- ---------------------------------------------------------------- arm's-length sales
DROP TABLE IF EXISTS sale;
CREATE TABLE sale (
  pin        TEXT NOT NULL,
  sale_date  TEXT NOT NULL,   -- YYYY-MM-DD
  price      REAL NOT NULL,
  doc_no     TEXT,
  deed_type  TEXT,
  class      TEXT,
  nbhd       TEXT
);

INSERT INTO sale
SELECT pin, substr(sale_date, 1, 10), CAST(sale_price AS REAL), doc_no, deed_type, class, nbhd
FROM raw_sales
WHERE COALESCE(is_multisale, 'false') = 'false'
  AND COALESCE(sale_filter_same_sale_within_365, 'false') = 'false'
  AND COALESCE(sale_filter_less_than_10k, 'false') = 'false'
  AND COALESCE(sale_filter_deed_type, 'false') = 'false'
  AND CAST(sale_price AS REAL) > 0;

CREATE INDEX sale_pin ON sale(pin);
CREATE INDEX sale_nbhd ON sale(nbhd, class, sale_date);

-- ---------------------------------------------------------------- Board of Review appeal outcomes
DROP TABLE IF EXISTS bor_appeal;
CREATE TABLE bor_appeal (
  pin         TEXT NOT NULL,
  tax_year    INTEGER NOT NULL,
  class       TEXT,        -- 3-digit Assessor class (source mixes '203' and '20300')
  majorclass  TEXT,
  appeal_type TEXT,
  result      TEXT,        -- Decrease / No Change / Increase
  pro_se      INTEGER,     -- 1 if filed by the taxpayer
  av_before   REAL,
  av_after    REAL,
  reason      TEXT
);

INSERT INTO bor_appeal
SELECT pin, CAST(CAST(tax_year AS REAL) AS INTEGER), substr(class, 1, 3), majorclass, appealtypedescription, result,
       COALESCE(attorneycode = 'Individual/Pro Se', 0),  -- 10 rows (TY2024) have no attorneycode
       CAST(assessor_totalvalue AS REAL), CAST(bor_totalvalue AS REAL),
       COALESCE(changereasondescription, nochangereasondescription)
FROM raw_bor_appeals;

CREATE INDEX bor_appeal_pin ON bor_appeal(pin, tax_year);

-- ---------------------------------------------------------------- Assessor appeal outcomes
DROP TABLE IF EXISTS ccao_appeal;
CREATE TABLE ccao_appeal (
  pin        TEXT NOT NULL,
  year       INTEGER NOT NULL,
  class      TEXT,
  status     TEXT,
  change     TEXT,
  agent      TEXT,
  av_before  REAL,
  av_after   REAL,
  reason     TEXT
);

INSERT INTO ccao_appeal
SELECT pin, CAST(CAST(year AS REAL) AS INTEGER), class, status, change, agent_name,
       CAST(mailed_tot AS REAL), CAST(certified_tot AS REAL), reason_desc1
FROM raw_ccao_appeals;

CREATE INDEX ccao_appeal_pin ON ccao_appeal(pin, year);

-- ---------------------------------------------------------------- neighborhood appeal stats
-- Residential (non-condo) BOR outcomes by assessor neighborhood, last 3 tax years.
-- This is the "how did appeals like yours turn out" number.
DROP TABLE IF EXISTS nbhd_bor_stats;
CREATE TABLE nbhd_bor_stats (
  nbhd            TEXT NOT NULL,
  pro_se          INTEGER NOT NULL,
  n_appeals       INTEGER,
  n_decrease      INTEGER,
  win_rate        REAL,
  avg_cut_pct     REAL,     -- among decreases, (before-after)/before
  first_year      INTEGER,
  last_year       INTEGER,
  PRIMARY KEY (nbhd, pro_se)
) WITHOUT ROWID;

INSERT INTO nbhd_bor_stats
SELECT p.nbhd, b.pro_se, COUNT(*),
       SUM(b.result = 'Decrease'),
       1.0 * SUM(b.result = 'Decrease') / COUNT(*),
       AVG(CASE WHEN b.result = 'Decrease' AND b.av_before > 0
                THEN (b.av_before - b.av_after) / b.av_before END),
       MIN(b.tax_year), MAX(b.tax_year)
FROM bor_appeal b
JOIN parcel p ON p.pin = b.pin
WHERE b.majorclass = 'Residential'
  AND b.class NOT IN ('299', '399')
  AND b.tax_year >= (SELECT MAX(tax_year) - 2 FROM bor_appeal)
GROUP BY p.nbhd, b.pro_se;

-- ---------------------------------------------------------------- tax bills: exemptions (PTAXSIM)
-- From the Assessor's PTAXSIM database (ingest.ImportPTAXSIM), not Socrata. A
-- build without it (live mode, the synthetic test builder) gets empty tables.
-- Only the homeowner exemption is ever copied: the senior, freeze, disabled
-- persons and veterans exemptions reveal a household's age, disability or
-- service and never enter this database.
CREATE TABLE IF NOT EXISTS raw_ptaxsim_pin (pin, year, tax_code_num, av_clerk, exe_homeowner);
CREATE TABLE IF NOT EXISTS raw_ptaxsim_tax_code (year, tax_code_num, tax_code_rate);
CREATE TABLE IF NOT EXISTS raw_ptaxsim_eq_factor (year, eq_factor_final);
CREATE TABLE IF NOT EXISTS raw_ptaxsim_source (db_version, created_at, downloaded, url, first_year, last_year, pin_rows);

-- One row per residential (class 2xx) PIN per tax year on the Clerk's books.
DROP TABLE IF EXISTS exemption;
CREATE TABLE exemption (
  pin        TEXT NOT NULL,
  year       INTEGER NOT NULL,   -- tax year; the bill is paid the next year
  tax_code   TEXT,               -- joins tax_rate
  av         REAL,               -- the Clerk's AV, the one the bill used
  homeowner  REAL NOT NULL,      -- homeowner exemption on the bill, in EAV; 0 = none
  PRIMARY KEY (pin, year)
) WITHOUT ROWID;

INSERT INTO exemption
SELECT pin, CAST(CAST(year AS REAL) AS INTEGER), tax_code_num, CAST(av_clerk AS REAL), CAST(exe_homeowner AS REAL)
FROM raw_ptaxsim_pin;

-- Composite rate of each tax code, in percent (the Clerk's 6.999 = 6.999%).
DROP TABLE IF EXISTS tax_rate;
CREATE TABLE tax_rate (
  year      INTEGER NOT NULL,
  tax_code  TEXT NOT NULL,
  rate      REAL NOT NULL,
  PRIMARY KEY (year, tax_code)
) WITHOUT ROWID;

INSERT INTO tax_rate
SELECT CAST(CAST(year AS REAL) AS INTEGER), tax_code_num, CAST(tax_code_rate AS REAL) FROM raw_ptaxsim_tax_code;

-- Per tax year: the final state equalizer, and the homeowner exemption on most
-- bills that had one (the most common amount; $10,000 of EAV in 2021–2025).
DROP TABLE IF EXISTS tax_year;
CREATE TABLE tax_year (
  year               INTEGER PRIMARY KEY,
  equalizer          REAL,
  homeowner_typical  REAL
);

INSERT INTO tax_year
SELECT CAST(CAST(e.year AS REAL) AS INTEGER), CAST(e.eq_factor_final AS REAL),
       (SELECT homeowner FROM exemption x WHERE x.year = CAST(CAST(e.year AS REAL) AS INTEGER) AND homeowner > 0
        GROUP BY homeowner ORDER BY COUNT(*) DESC, homeowner LIMIT 1)
FROM raw_ptaxsim_eq_factor e;

-- Where non-Socrata data came from: version, release and download dates, and
-- what the source itself has (rows and years), which refresh.Check compares
-- with the typed table.
DROP TABLE IF EXISTS data_source;
CREATE TABLE data_source (
  name        TEXT PRIMARY KEY,
  version     TEXT,
  released    TEXT,
  downloaded  TEXT,
  url         TEXT,
  first_year  INTEGER,
  last_year   INTEGER,
  rows        INTEGER
);

INSERT INTO data_source
SELECT 'ptaxsim', db_version, created_at, downloaded, url,
       CAST(first_year AS INTEGER), CAST(last_year AS INTEGER), CAST(pin_rows AS INTEGER)
FROM raw_ptaxsim_source;

-- ---------------------------------------------------------------- comp-search indexes
CREATE INDEX IF NOT EXISTS parcel_nbhd ON parcel(nbhd, class);
CREATE INDEX IF NOT EXISTS parcel_address ON parcel(address);  -- prefix search on the site
CREATE INDEX IF NOT EXISTS assessment_year ON assessment(year, nbhd, class);

ANALYZE;
