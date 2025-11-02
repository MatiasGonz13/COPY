import pandas as pd
import requests

API_BASE = "http://localhost:8080"

tablas_files = [
    "data/Usuario.csv",
    "data/Libro.csv",
    "data/Prestamo.csv",
    "data/Venta.csv",
]

tablas_endpoint = [
    "users",
    "books",
    "loans",
    "sales",
]

for i in range(len(tablas_files)):
    tabla = tablas_files[i]
    endpoint = tablas_endpoint[i]
    df = pd.read_csv(tabla)
    print(f"Uploading {tabla}...")

    for _, row in df.iterrows():
        data = row.to_dict()
        response = requests.post(f"{API_BASE}/{endpoint}", json=data)
        if response.status_code == 200:
            print("Inserted")
        else:
            print("Failed")
