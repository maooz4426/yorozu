.PHONY: db/up db/apply db/diff db/migrate db/status gen server/run

db/up:
	docker compose up -d --wait

db/apply:
	atlas schema apply --env local

db/diff:
	atlas migrate diff $(name) --env versioned

db/migrate:
	docker compose exec mysql mysql -uroot -proot -e 'CREATE DATABASE IF NOT EXISTS app_versioned'
	atlas migrate apply --env versioned

db/status:
	atlas migrate status --env versioned

# 生成したファイルの一覧を作り、すべて成功したら、一覧にない古い生成物を消す
gen: export GENERATED_FILES := $(CURDIR)/tmp/generated_files.txt
gen:
	mkdir -p tmp
	: > $(GENERATED_FILES)
	go tool buf generate
	go tool gen-file-remover $(GENERATED_FILES)

server/run:
	go run ./cmd/server
