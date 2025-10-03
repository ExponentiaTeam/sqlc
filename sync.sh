# ==== config ====
SRC_PRJ=loe-em-prj-tst-01-02-dev
SRC_DS=stg_LORWEB
SRC_TBL=lorweb_internal_roles
SRC_KEY=~/Documents/admin/bigquery_lorweb_credentials.json

DST_PRJ=gifted-airway-459807-s9
DST_DS=stg_LORWEB
DST_TBL=lorweb_internal_roles
DST_KEY=~/Downloads/gifted-airway-459807-s9-4ed426173235.json

CSV=/tmp/${SRC_TBL}.csv

# ---- 1) SOURCE → export CSV (no header) ----
export GOOGLE_APPLICATION_CREDENTIALS="$SRC_KEY"
gcloud auth activate-service-account --key-file="$SRC_KEY"
gcloud config set project "$SRC_PRJ"

bq query --nouse_legacy_sql --format=csv --headless \
"SELECT * FROM \`$SRC_PRJ.$SRC_DS.$SRC_TBL\` LIMIT 200" > "$CSV"

# ---- 2) DEST → DROP and LOAD (recreate schema) ----
export GOOGLE_APPLICATION_CREDENTIALS="$DST_KEY"
gcloud auth activate-service-account --key-file="$DST_KEY"
gcloud config set project "$DST_PRJ"

# Drop existing table if it exists (ignore error if not there)
bq rm -f -t "$DST_PRJ:$DST_DS.$DST_TBL" || true

# Create new table from the data with autodetected schema
bq load --autodetect --source_format=CSV \
"$DST_PRJ:$DST_DS.$DST_TBL" "$CSV"

