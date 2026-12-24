package oracle

// The reference tool for tables. Two readers that share no code read the whole
// file, and have to agree on what is in it: pyarrow, which most programs in
// Python stand on, and duckdb, which reads the format with its own.
const pythonParquetScript = `
import sys

def refuse(why):
    print("FAIL", str(why).replace("\\n", " ")[:300]); sys.exit(1)

try:
    import duckdb
    import pyarrow.parquet as pq
except ImportError:
    print("SKIP no pyarrow or duckdb"); sys.exit(0)

path = sys.argv[1]
try:
    table = pq.ParquetFile(path).read()
    rows = table.to_pylist()
    names = table.column_names
except Exception as exc:
    refuse(f"pyarrow: {exc}")
try:
    with duckdb.connect() as c:
        c.execute("set timezone='UTC'")
        cursor = c.execute("select * from read_parquet(?)", [path])
        found = cursor.fetchall()
        one = c.execute("select count(*) from read_parquet(?) where id = 1", [path]).fetchone()[0]
except Exception as exc:
    refuse(f"duckdb: {exc}")
if not rows:
    refuse("no row came back")
if len(set(names)) != len(names):
    refuse(f"two columns have one name: {names}")
if pq.read_metadata(path).num_rows != len(rows) or len(found) != len(rows):
    refuse(f"the file states {pq.read_metadata(path).num_rows} rows, pyarrow reads {len(rows)} and duckdb {len(found)}")
if one != 1:
    refuse(f"a filter on the first id finds {one} rows")
for n, (a, b) in enumerate(zip(rows, found), 1):
    # The oldest kind of time says no zone, and nanoseconds come back as another
    # type of time, so times are compared by what they read as in UTC.
    a, b = ([str(v).removesuffix("+00:00") if k == "created" else v for k, v in zip(names, row)] for row in (a.values(), b))
    if a != b:
        refuse(f"row {n} is {a} to pyarrow and {b} to duckdb")
    if a[0] != n or not isinstance(a[names.index("name")], str):
        refuse(f"row {n} is {a}")
print("OK", len(rows), "rows")
`
