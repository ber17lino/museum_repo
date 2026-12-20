#!/bin/bash

cd "$(dirname "$0")/.." || exit

buf generate api \
  --path api/models/item_model.proto \
  --path api/catalog_api/catalog.proto \
  --path api/movement_api/movement.proto
