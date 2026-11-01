set -a
source .env
set +a

DATABASE_URL=$(python3 -c '
import os
from urllib.parse import quote

user = quote(os.environ.get("POSTGRES_USER", ""))
password = quote(os.environ.get("POSTGRES_PASSWORD", ""))
database = quote(os.environ.get("POSTGRES_DB", ""))

print(f"postgresql://{user}:{password}@localhost:5432/{database}?sslmode=disable")
')

goose -dir db/migrations postgres "$DATABASE_URL" up