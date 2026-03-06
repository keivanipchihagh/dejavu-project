#!/bin/bash
pg_dump -U $POSTGRES_USER -F c $POSTGRES_DB > /backups/dump_$(date +\%F).dump