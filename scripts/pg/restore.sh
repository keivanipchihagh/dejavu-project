#!/bin/bash

# Usage: ./scripts/pg_restore.sh /path/to/dumpfile.dump

set -e

DUMPFILE=$1

if [ -z "$DUMPFILE" ]; then
  echo "Usage: $0 /path/to/dumpfile.dump"
  exit 1
fi

if [ ! -f "$DUMPFILE" ]; then
  echo "Dump file not found: $DUMPFILE"
  exit 1
fi

# Ensure these environment variables are set
: ${POSTGRES_USER:?"POSTGRES_USER not set"}
: ${POSTGRES_DB:?"POSTGRES_DB not set"}

echo "Restoring database $POSTGRES_DB from $DUMPFILE with triggers disabled..."

pg_restore -U "$POSTGRES_USER" --dbname="$POSTGRES_DB" --disable-triggers --no-owner --no-privileges "$DUMPFILE"

if [ $? -eq 0 ]; then
  echo "Restore completed successfully."
else
  echo "Restore failed."
  exit 1
fi
