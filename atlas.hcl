locals {
  src = "file://db/schema"
  # 差分の計算に使う空のDB。Atlasがコンテナを立てて、終わったら消す
  dev = "docker://mysql/8.4/dev"
}

# 宣言的マイグレーション。DBをdb/schemaの状態に合わせる
env "local" {
  url = "mysql://app:app@localhost:3306/app"
  dev = local.dev
  schema {
    src = local.src
  }
}

# バージョン付きマイグレーション。db/migrationsに積んだファイルを適用する
env "versioned" {
  url = "mysql://root:root@localhost:3306/app_versioned"
  dev = local.dev
  schema {
    src = local.src
  }
  migration {
    dir = "file://db/migrations"
  }
}
