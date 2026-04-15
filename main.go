#!/usr/bin/env python3
"""
PostgreSQL - PostgreSQL client tool
Connect and query PostgreSQL databases
"""
import sys
import psycopg2

def connect(host="localhost", port=5432, db="postgres", user="postgres", password=""):
    return psycopg2.connect(host=host, port=port, dbname=db, user=user, password=password)

def list_tables(conn):
    cur = conn.cursor()
    cur.execute("SELECT table_name FROM information_schema.tables WHERE table_schema='public'")
    for row in cur.fetchall():
        print(row[0])

def describe_table(conn, table):
    cur = conn.cursor()
    cur.execute(f"""
        SELECT column_name, data_type, is_nullable 
        FROM information_schema.columns 
        WHERE table_name = '{table}'
    """)
    print(f"{'Column':<30} {'Type':<20} {'Nullable'}")
    print("-" * 60)
    for row in cur.fetchall():
        print(f"{row[0]:<30} {row[1]:<20} {row[2]}")

def query(conn, sql):
    cur = conn.cursor()
    cur.execute(sql)
    if sql.strip().upper().startswith("SELECT"):
        rows = cur.fetchall()
        print(f"{len(rows)} rows returned")
        for row in rows[:10]:
            print(row)
        if len(rows) > 10:
            print(f"... and {len(rows) - 10} more rows")
    else:
        conn.commit()
        print(f"Query executed, {cur.rowcount} rows affected")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: postgresql <connect|tables|describe|query> [args]")
        sys.exit(1)
    
    cmd = sys.argv[1]
    
    if cmd == "connect":
        try:
            conn = connect()
            print("Connected!")
            list_tables(conn)
            conn.close()
        except Exception as e:
            print(f"Error: {e}")
    elif cmd == "tables":
        conn = connect()
        list_tables(conn)
        conn.close()
    elif cmd == "describe" and len(sys.argv) > 2:
        conn = connect()
        describe_table(conn, sys.argv[2])
        conn.close()
