-- Lake County's adapter: turns raw_lake_* tables into the typed tables the
-- engine reads (the same columns as internal/ingest/build.sql's, in
-- lake.db). Run by "assessgap db lake-build". Idempotent.
--
-- raw_lake_gis     the county GIS layer (WABParcels/MapServer/12), land use 40
-- raw_lake_meta    the fetch: roll_year (the GIS _assyr year), fetched, requests
-- raw_lake_extract optional: the county Data Extract, allow-listed columns only
-- raw_lake_docket  optional: Board of Review docket lines, no names (layer 5)
--
-- GIS _assyr is the current roll (roll_year); _taxyr is the year before,
-- final after the Board (docs/design/multi-county.md, from the 2026-12-08
-- spike). Each Data Extract has an ASMT_YEAR y, a year behind GIS: its
-- blue_* are y's township assessor roll (pre-Board), its _assyr y's final
-- and its _taxyr y-1's final. Several extracts may be loaded (db
-- import-lake-extract keeps each year's): the newest gives the style and the
-- sales, and every one gives its years' values, for the backtest.

PRAGMA foreign_keys = OFF;

CREATE TABLE IF NOT EXISTS raw_lake_extract (pin, asmt_year, card, style_desc, blue_bldg, blue_land, blue_totl,
  assess_bldg_assyr, assess_land_assyr, assess_total_assyr, assess_bldg_taxyr, assess_land_taxyr, assess_total_taxyr, sale_amt1, sale_date1, qual_sale1, sale_amt2, sale_date2, qual_sale2,
  liv_sq_ft, stories, improve_year_built);
CREATE TABLE IF NOT EXISTS raw_lake_docket (year, township, pin, case_no, agent, appeal_type, av_before, av_change, av_after, land_use);

DROP TABLE IF EXISTS lake_meta;
CREATE TABLE lake_meta (
  roll_year  INTEGER NOT NULL,   -- GIS _assyr's year
  fetched    TEXT,               -- date of the GIS fetch
  requests   INTEGER,
  extract_year INTEGER           -- the newest Data Extract's ASMT_YEAR, NULL when none is loaded
);
INSERT INTO lake_meta
SELECT CAST(roll_year AS INTEGER), fetched, CAST(requests AS INTEGER),
       (SELECT CAST(MAX(CAST(asmt_year AS REAL)) AS INTEGER) FROM raw_lake_extract)
FROM raw_lake_meta LIMIT 1;

-- One GIS row per PIN (the lowest OBJECTID); n_rows counts them.
DROP TABLE IF EXISTS lake_gis1;
CREATE TEMP TABLE lake_gis1 AS
SELECT * FROM (
  SELECT *, ROW_NUMBER() OVER (PARTITION BY replace(pin, '-', '') ORDER BY CAST(objectid AS INTEGER)) rn,
         COUNT(*) OVER (PARTITION BY replace(pin, '-', '')) n_rows
  FROM raw_lake_gis)
WHERE rn = 1;
CREATE INDEX temp.lake_gis1_pin ON lake_gis1(pin);

-- One row per PIN and extract year: the first card. n_cards counts the rows.
DROP TABLE IF EXISTS lake_xy;
CREATE TEMP TABLE lake_xy AS
SELECT x.*, n.n_cards FROM (
  SELECT *, replace(pin, '-', '') p, CAST(CAST(asmt_year AS REAL) AS INTEGER) y,
         ROW_NUMBER() OVER (PARTITION BY replace(pin, '-', ''), CAST(asmt_year AS REAL) ORDER BY CAST(card AS REAL), rowid) rn
  FROM raw_lake_extract) x
JOIN (SELECT replace(pin, '-', '') p, CAST(CAST(asmt_year AS REAL) AS INTEGER) y, COUNT(*) n_cards FROM raw_lake_extract GROUP BY 1, 2) n
  ON n.p = x.p AND n.y = x.y
WHERE x.rn = 1;
CREATE INDEX temp.lake_xy_p ON lake_xy(p, y);

-- The newest extract's row per PIN: the style, the sales, the cards.
DROP TABLE IF EXISTS lake_x1;
CREATE TEMP TABLE lake_x1 AS
SELECT * FROM lake_xy WHERE y = (SELECT MAX(y) FROM lake_xy);
CREATE INDEX temp.lake_x1_p ON lake_x1(p);

-- The class: the GIS house type code for a residential parcel the engine
-- compares; otherwise a word the engine reads as out of scope. A home whose
-- extract style says it isn't a single-family home is out of scope as that
-- style. A home with no style on record (the 6 non-reporting townships, or
-- any home when no extract is loaded) is out of scope as "X<code>" when its
-- house type is mostly condo, townhouse or multi-unit where styles are known
-- (the spike, §1: each 58% or more not single-family). A known single-family
-- style keeps its house type code.
DROP TABLE IF EXISTS lake_class;
CREATE TEMP TABLE lake_class AS
SELECT replace(g.pin, '-', '') pin,
  CASE
    WHEN COALESCE(g.prop_class_pardat, '') <> 'RES' THEN 'NONRES'
    WHEN x.style_desc IN ('CONDO', 'TOWNHOUSE', 'DUPLEX', '2 UNIT RESIDENCE (NON-DUPLEX)', '3-4 UNIT RESIDENCE',
                          '5+ UNIT RESIDENCE', 'MULTI DWELLINGS') THEN x.style_desc
    WHEN COALESCE(trim(g.housetypecode), '') = '' THEN ''
    WHEN COALESCE(x.style_desc, '') <> '' THEN trim(g.housetypecode)
    WHEN trim(g.housetypecode) IN ('2', '19', '40', '82', '83', '84', '85', '118', '136', '137', '146') THEN 'X' || trim(g.housetypecode)
    ELSE trim(g.housetypecode)
  END class
FROM lake_gis1 g LEFT JOIN lake_x1 x ON x.p = replace(g.pin, '-', '');
CREATE INDEX temp.lake_class_pin ON lake_class(pin);

-- ---------------------------------------------------------------- parcels
DROP TABLE IF EXISTS parcel;
CREATE TABLE parcel (
  pin            TEXT PRIMARY KEY,
  class          TEXT,
  township_code  TEXT,
  township_name  TEXT,
  nbhd           TEXT,          -- the GIS neighborhood number (7 characters)
  tax_code       TEXT,
  municipality   TEXT,
  lat            REAL,
  lon            REAL,
  address        TEXT,          -- the situs (property) address, for search and display only
  city           TEXT,
  zip            TEXT
) WITHOUT ROWID;

INSERT INTO parcel
SELECT replace(g.pin, '-', ''), c.class, NULL, trim(g.townshipname), trim(g.nghbr_num), NULL, NULL,
       CAST(g.inside_y AS REAL), CAST(g.inside_x AS REAL),
       NULLIF(upper(trim(g.situs_addr_line_1)), ''), NULLIF(upper(trim(g.situs_addr_city)), ''), NULLIF(trim(g.situs_addr_zip_legdat), '')
FROM lake_gis1 g JOIN lake_class c ON c.pin = replace(g.pin, '-', '');

-- ---------------------------------------------------------------- assessed values
-- Stages: mailed = the township assessor's roll as published (Lake's
-- "assessor" stage), board = final after the Board. certified is Cook's and
-- stays NULL. Values of 0 or less are not on record.
DROP TABLE IF EXISTS assessment;
CREATE TABLE assessment (
  pin        TEXT NOT NULL,
  year       INTEGER NOT NULL,
  class      TEXT,
  nbhd       TEXT,
  mailed     REAL,
  certified  REAL,
  board      REAL,
  mailed_bldg     REAL,
  mailed_land     REAL,
  certified_bldg  REAL,
  certified_land  REAL,
  board_bldg      REAL,
  board_land      REAL,
  PRIMARY KEY (pin, year)
) WITHOUT ROWID;

-- The current roll, from GIS _assyr.
INSERT INTO assessment (pin, year, class, nbhd, mailed, mailed_bldg, mailed_land)
SELECT p.pin, m.roll_year, p.class, p.nbhd,
       NULLIF(CAST(g.assess_total_assyr AS REAL), 0), CAST(g.assess_bldg_assyr AS REAL), CAST(g.assess_land_assyr AS REAL)
FROM lake_gis1 g JOIN parcel p ON p.pin = replace(g.pin, '-', '') CROSS JOIN lake_meta m
WHERE CAST(g.assess_total_assyr AS REAL) > 0;

-- Earlier years, each value from where it is published: GIS _taxyr is the
-- year before's final (src 0); each extract year y gives y's pre-Board roll
-- and final (src 1) and y-1's final (src 2). Where two give a year's final,
-- GIS wins, then the extract for that year.
DROP TABLE IF EXISTS lake_av;
CREATE TEMP TABLE lake_av (pin, year, src, mailed, mailed_bldg, mailed_land, board, board_bldg, board_land);
INSERT INTO lake_av
SELECT replace(g.pin, '-', ''), m.roll_year - 1, 0, NULL, NULL, NULL,
       NULLIF(CAST(g.assess_total_taxyr AS REAL), 0), CAST(g.assess_bldg_taxyr AS REAL), CAST(g.assess_land_taxyr AS REAL)
FROM lake_gis1 g CROSS JOIN lake_meta m;
INSERT INTO lake_av
SELECT p, y, 1, NULLIF(CAST(blue_totl AS REAL), 0), CAST(blue_bldg AS REAL), CAST(blue_land AS REAL),
       NULLIF(CAST(assess_total_assyr AS REAL), 0), CAST(assess_bldg_assyr AS REAL), CAST(assess_land_assyr AS REAL)
FROM lake_xy;
INSERT INTO lake_av
SELECT p, y - 1, 2, NULL, NULL, NULL,
       NULLIF(CAST(assess_total_taxyr AS REAL), 0), CAST(assess_bldg_taxyr AS REAL), CAST(assess_land_taxyr AS REAL)
FROM lake_xy;
CREATE INDEX temp.lake_av_pin ON lake_av(pin, year, src);

WITH fin AS (
  SELECT pin, year, board, board_bldg, board_land,
         ROW_NUMBER() OVER (PARTITION BY pin, year ORDER BY board IS NULL, src) rn
  FROM lake_av
), pre AS (
  SELECT pin, year, mailed, mailed_bldg, mailed_land FROM lake_av WHERE src = 1 AND mailed IS NOT NULL
)
INSERT INTO assessment (pin, year, class, nbhd, mailed, mailed_bldg, mailed_land, board, board_bldg, board_land)
SELECT p.pin, f.year, p.class, p.nbhd, pre.mailed, pre.mailed_bldg, pre.mailed_land,
       f.board, CASE WHEN f.board IS NOT NULL THEN f.board_bldg END, CASE WHEN f.board IS NOT NULL THEN f.board_land END
FROM fin f JOIN parcel p ON p.pin = f.pin CROSS JOIN lake_meta m
LEFT JOIN pre ON pre.pin = f.pin AND pre.year = f.year
WHERE f.rn = 1 AND f.year < m.roll_year AND (f.board IS NOT NULL OR pre.mailed IS NOT NULL);

-- ---------------------------------------------------------------- characteristics
-- From GIS: it is the one source that has them for all 18 townships. The
-- words follow Cook's where they mean the same (comps/describe.go). Lake has
-- no room count, basement type, fireplaces or garage in cars: NULL.
DROP TABLE IF EXISTS res_char;
CREATE TABLE res_char (
  pin         TEXT PRIMARY KEY,
  year        INTEGER,
  class       TEXT,
  bldg_sf     REAL,          -- above-grade living area (the Board's AGLA)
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
  num_cards   INTEGER        -- buildings: 2 when GIS marks the parcel multi-building
) WITHOUT ROWID;

INSERT INTO res_char
SELECT p.pin, m.roll_year, p.class,
       NULLIF(CAST(g.liv_sq_ft AS REAL), 0), NULLIF(CAST(g.lot_area_sf AS REAL), 0),
       NULLIF(CAST(CAST(g.improve_year_built AS REAL) AS INTEGER), 0),
       -- GIS writes 0 where bedrooms or full baths aren't recorded (most homes
       -- in Shields, Moraine and Grant): not on record, like sq ft and year.
       NULLIF(CAST(CAST(g.bedroom_count AS REAL) AS INTEGER), 0),
       NULLIF(CAST(CAST(g.full_baths AS REAL) AS INTEGER), 0), CAST(CAST(g.half_baths AS REAL) AS INTEGER),
       NULL, NULL,
       CASE upper(trim(g.stories))
         WHEN '1 STORY' THEN '1 Story' WHEN '1.5 STORY' THEN '1.5 Story' WHEN '2 STORY' THEN '2 Story'
         ELSE NULLIF(lower(trim(g.stories)), '') END,
       NULLIF(trim(g.const_type), ''), NULL, NULL, NULL,
       CASE upper(trim(g.central_air)) WHEN 'Y' THEN 'Central A/C' WHEN 'N' THEN 'No Central A/C' END,
       NULL,
       NULLIF(trim(g.qual_grade), ''), NULLIF(trim(g.condition), ''),
       CASE WHEN upper(COALESCE(g.multi_bldg, '')) = 'Y' OR g.n_rows > 1 OR COALESCE(x.n_cards, 1) > 1 THEN 2 ELSE 1 END
FROM lake_gis1 g JOIN parcel p ON p.pin = replace(g.pin, '-', '') CROSS JOIN lake_meta m
LEFT JOIN lake_x1 x ON x.p = p.pin;

-- Each Data Extract year's records, for lake-backtest only (never served;
-- the same columns as res_char, as Cook's res_char_year): the year's above-
-- grade living area, stories and year built from its extract, the rest from
-- GIS. The extract has no characteristics for the 6 non-reporting townships;
-- their homes, and any the extract leaves blank, keep today's GIS record.
DROP TABLE IF EXISTS res_char_year;
CREATE TABLE res_char_year (
  pin TEXT NOT NULL, year INTEGER NOT NULL, class TEXT, bldg_sf REAL, land_sf REAL, yrblt INTEGER,
  beds INTEGER, fbath INTEGER, hbath INTEGER, rooms INTEGER, apts TEXT, type_resd TEXT, ext_wall TEXT,
  bsmt TEXT, bsmt_fin TEXT, garage TEXT, air TEXT, frpl INTEGER, cnst_qlty TEXT, repair_cnd TEXT, num_cards INTEGER,
  PRIMARY KEY (pin, year)
) WITHOUT ROWID;

INSERT INTO res_char_year
SELECT r.pin, y.y, r.class,
       CASE WHEN CAST(x.liv_sq_ft AS REAL) > 0 THEN CAST(x.liv_sq_ft AS REAL) ELSE r.bldg_sf END,
       r.land_sf,
       CASE WHEN CAST(x.liv_sq_ft AS REAL) > 0 THEN COALESCE(NULLIF(CAST(CAST(x.improve_year_built AS REAL) AS INTEGER), 0), r.yrblt) ELSE r.yrblt END,
       r.beds, r.fbath, r.hbath, r.rooms, r.apts,
       CASE WHEN CAST(x.liv_sq_ft AS REAL) > 0 THEN
         COALESCE(CASE upper(trim(x.stories))
           WHEN '1 STORY' THEN '1 Story' WHEN '1.5 STORY' THEN '1.5 Story' WHEN '2 STORY' THEN '2 Story'
           ELSE NULLIF(lower(trim(x.stories)), '') END, r.type_resd)
       ELSE r.type_resd END,
       r.ext_wall, r.bsmt, r.bsmt_fin, r.garage, r.air, r.frpl, r.cnst_qlty, r.repair_cnd, r.num_cards
FROM res_char r CROSS JOIN (SELECT DISTINCT y FROM lake_xy) y
LEFT JOIN lake_xy x ON x.p = r.pin AND x.y = y.y;

-- ---------------------------------------------------------------- sales
-- Qualified sales only ("Q" in the extract: the county's own arm's-length
-- flag), the last two per PIN that the extract carries. Dates arrive as
-- Excel serial days (1 = 1900-01-01, with Excel's 1900 leap-year bug, so
-- day 0 is 1899-12-30). No deed or document numbers are kept.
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
SELECT x.p, date('1899-12-30', '+' || CAST(CAST(s.d AS REAL) AS INTEGER) || ' days'), CAST(s.amt AS REAL), NULL, NULL, p.class, p.nbhd
FROM lake_x1 x JOIN parcel p ON p.pin = x.p
-- The extract sometimes repeats one sale in both slots: UNION keeps it once.
JOIN (SELECT p, sale_amt1 amt, sale_date1 d, qual_sale1 q FROM lake_x1
      UNION SELECT p, sale_amt2, sale_date2, qual_sale2 FROM lake_x1) s ON s.p = x.p
WHERE s.q = 'Q' AND CAST(s.amt AS REAL) > 0 AND CAST(s.d AS REAL) > 0;

CREATE INDEX sale_pin ON sale(pin);

-- ---------------------------------------------------------------- Board of Review docket lines
-- Data only, shown nowhere (layer 5): year, PIN, case, appeal type (C
-- complaint, B Board of Review request), whether an agent is listed, AV
-- before, the change and after, and the land use code. No names are ever
-- read into raw_lake_docket.
DROP TABLE IF EXISTS bor_appeal;
CREATE TABLE bor_appeal (
  pin          TEXT NOT NULL,
  tax_year     INTEGER NOT NULL,
  case_no      TEXT,
  appeal_type  TEXT,
  agent        INTEGER,       -- 1 when the docket lists an agent, 0 when blank (self-filed)
  av_before    REAL,
  av_change    REAL,
  av_after     REAL,
  land_use     TEXT
);

INSERT INTO bor_appeal
SELECT replace(pin, '-', ''), CAST(CAST(year AS REAL) AS INTEGER), case_no, appeal_type, CAST(agent AS INTEGER),
       CAST(av_before AS REAL), CAST(av_change AS REAL), CAST(av_after AS REAL), land_use
FROM raw_lake_docket;

CREATE INDEX bor_appeal_pin ON bor_appeal(pin, tax_year);

-- ---------------------------------------------------------------- comp-search indexes
CREATE INDEX IF NOT EXISTS parcel_nbhd ON parcel(nbhd, class);
CREATE INDEX IF NOT EXISTS parcel_address ON parcel(address);
CREATE INDEX IF NOT EXISTS assessment_year ON assessment(year, nbhd, class);

ANALYZE;
