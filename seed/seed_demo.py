"""Seeds a believable demo hospital so every screen has data.

Creates through the server's own API-key routes (/v1/api/...) so every
business rule runs (registration, visit/encounter rules, order pricing,
bill generation, file uploads into the files store), then uses SQL only
for what the API can't express: spreading history over the last 60 days,
historical statuses, notifications and payment providers.

Drugs and orderables come from the concept dictionary actually seeded
(`tabibu concepts seed`): every drug is a Drug-class concept, every lab /
imaging / procedure orderable one of those concepts.

Credentials are never stored here — read at runtime from the server's own
(git-ignored) config: the first API key in tabibu.toml and DB_URL from
.env (or the TABIBU_API_KEY / DB_URL environment variables).

Prerequisites: server running, migrations applied, concepts seeded, images
fetched (seed/fetch_assets.py). From backend/tabibu-server:

    uv run --with requests --with "psycopg[binary]" --with pillow python seed/seed_demo.py
"""
from __future__ import annotations

import datetime as dt
import io
import json
import os
import pathlib
import random
import sys
import tomllib

import psycopg
import requests

SERVER_DIR = pathlib.Path(__file__).resolve().parent.parent
ASSETS = SERVER_DIR / "seed" / "assets"
STAFF_PASSWORD = "Tabibu@2026"  # demo staff accounts only


def _config():
    key = os.environ.get("TABIBU_API_KEY")
    if not key:
        cfg = tomllib.loads((SERVER_DIR / "tabibu.toml").read_text())
        key = (cfg.get("api_keys") or [{}])[0].get("key")
    dsn = os.environ.get("DB_URL")
    if not dsn and (SERVER_DIR / ".env").exists():
        for line in (SERVER_DIR / ".env").read_text().splitlines():
            if line.startswith("DB_URL="):
                dsn = line.split("=", 1)[1].strip().strip("'\"")
    if not key or not dsn:
        sys.exit("need an API key (tabibu.toml or TABIBU_API_KEY) and DB_URL (.env or env)")
    return key, dsn


KEY, DSN = _config()
API = os.environ.get("TABIBU_API", "http://localhost:3080/v1/api")
random.seed(int(os.environ.get("SEED", "42")))
S = requests.Session()
S.headers["Authorization"] = f"Bearer {KEY}"
DB = psycopg.connect(DSN, autocommit=True)
NOW = dt.datetime.now().astimezone()
TODAY = NOW.replace(hour=0, minute=0, second=0, microsecond=0)
STATS: dict[str, int] = {}
VERBOSE = bool(os.environ.get("SEED_VERBOSE"))


def bump(k, n=1):
    STATS[k] = STATS.get(k, 0) + n


def api(method, path, body=None, **kw):
    r = S.request(method, API + path, json=body, timeout=60, **kw)
    if r.status_code >= 400:
        bump("api_errors")
        if VERBOSE:
            print("  !", method, path, r.status_code, r.text[:200])
        return None
    if not r.content:
        return {}
    data = r.json()
    if isinstance(data, dict) and "data" in data and set(data) <= {"data", "meta"}:
        return data["data"]
    return data


def sql(q, *args):
    with DB.cursor() as cur:
        cur.execute(q, args)
        try:
            return cur.fetchall()
        except psycopg.ProgrammingError:
            return []


def upload(table, rid, key, kind, caption=None, primary=False, name=None, mime="image/jpeg", data=None):
    if data is None:
        path = ASSETS / f"{key}.jpg"
        if not path.exists():
            return None
        data = path.read_bytes()
    form = {"resource_table": table, "resource_id": str(rid), "kind": kind}
    if caption:
        form["caption"] = caption
    if primary:
        form["is_primary"] = "true"
    r = S.post(API + "/files/", files={"file": (name or f"{key}.jpg", data, mime)}, data=form, timeout=60)
    if r.status_code >= 400:
        bump("upload_errors")
        if VERBOSE:
            print("  ! upload", table, key, r.status_code, r.text[:160])
        return None
    bump("files")
    return r.json().get("data")


def at(day_offset: int, hour: float) -> dt.datetime:
    return TODAY + dt.timedelta(days=day_offset, hours=hour)


def phone():
    return f"+2547{random.randint(10000000, 99999999)}"


# ── Reference data ──────────────────────────────────────────────────────────

DEPARTMENTS = [
    ("Outpatient (OPD)", "OPD", "clinical", "General consultation", 2),
    ("Emergency", "EMR", "clinical", "Casualty", 3),
    ("Laboratory", "LAB", "diagnostics", "Clinical laboratory", 5),
    ("Pharmacy", "PHA", "support", "Dispensing", 6),
    ("Radiology", "RAD", "diagnostics", "Imaging", 7),
    ("Dental", "DEN", "clinical", "Dental clinic", 8),
    ("Maternity", "MAT", "clinical", "Antenatal & delivery", 9),
    ("Billing & Cashier", "BIL", "administrative", "Cashier", 10),
]


def departments():
    rows = (api("GET", "/admin/departments", params={"per_page": 100}) or {}).get("data", [])
    out = {d["code"]: d["id"] for d in rows}
    out.update({d["name"]: d["id"] for d in rows})
    return out


def make_logo() -> bytes:
    """A plain generated mark — the demo facility's own logo."""
    from PIL import Image, ImageDraw

    img = Image.new("RGB", (512, 512), (91, 61, 245))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle((206, 96, 306, 416), 24, fill="white")
    d.rounded_rectangle((96, 206, 416, 306), 24, fill="white")
    d.ellipse((226, 226, 286, 286), fill=(91, 61, 245))
    buf = io.BytesIO()
    img.save(buf, "PNG")
    return buf.getvalue()


def seed_reference():
    print("· installation, departments, payment providers")
    api("PUT", "/admin/installation", {
        "facility_name": "Tumaini Community Hospital", "kmhfl_code": "13023", "county": "Nairobi",
        "sub_county": "Westlands", "country": "Kenya", "currency_code": "KES",
    })
    have = departments()
    for name, code, group, cls, order in DEPARTMENTS:
        if code in have:
            continue
        if api("POST", "/admin/departments", {
            "name": name, "code": code, "department_group": group, "classification": cls,
            "display_order": order, "contact_phone": phone(), "contact_email": f"{code.lower()}@tumaini.health",
        }):
            bump("departments")
    for name, ptype, display in [("cash", "cash", "Cash"), ("mpesa", "mobile_money", "M-Pesa"),
                                 ("insurance", "insurance", "Insurance (SHA)")]:
        sql("insert into payment_providers (provider_name, provider_type, display_name) values (%s,%s,%s) "
            "on conflict do nothing", name, ptype, display)
    inst = api("GET", "/admin/installation")
    if inst and not sql("select 1 from files where resource_table = 'installations' and not voided"):
        upload("installations", inst["id"], "logo", "logo", data=make_logo(), name="tumaini-logo.png", mime="image/png")
    return departments()


ROLES = {
    "Clinician": ("clinical", "Doctors and clinical officers", [
        "patients:read", "patients:write", "persons:read", "visits:read", "visits:write", "clinical:read",
        "clinical:write", "orders:read", "orders:write", "billing:read", "inventory:read"]),
    "Nurse": ("nursing", "Triage, vitals and ward care", [
        "patients:read", "patients:write", "persons:read", "persons:write", "visits:read", "visits:write",
        "clinical:read", "clinical:write", "orders:read"]),
    "Receptionist": ("administrative", "Registration, appointments and the queue", [
        "patients:read", "patients:write", "persons:read", "persons:write", "visits:read", "visits:write",
        "billing:read"]),
    "Lab Technician": ("diagnostics", "Runs and reports lab tests", [
        "patients:read", "visits:read", "orders:read", "orders:write", "clinical:read", "clinical:write"]),
    "Pharmacist": ("pharmacy", "Dispensing and stock", [
        "patients:read", "visits:read", "orders:read", "orders:write", "inventory:read", "inventory:write"]),
    "Cashier": ("finance", "Bills and payments", [
        "patients:read", "visits:read", "orders:read", "billing:read", "billing:write"]),
    "Hospital Administrator": ("system", "Runs the installation — every privilege", None),
}


def seed_roles():
    print("· roles")
    have = {r["name"]: r["id"] for r in (api("GET", "/admin/roles", params={"per_page": 100}) or {}).get("data", [])}
    catalog = api("GET", "/admin/privileges") or {}
    every = [p["privilege"] for p in catalog.get("privileges", [])]
    for name, (group, desc, privs) in ROLES.items():
        rid = have.get(name)
        if not rid:
            r = api("POST", "/admin/roles", {"name": name, "group": group, "description": desc})
            if not r:
                continue
            rid = r["id"]
            bump("roles")
        api("POST", f"/admin/roles/{rid}/privileges", {"privileges": privs or every})
        have[name] = rid
    return have


GIVEN_M = ["Brian", "Kevin", "Dennis", "Collins", "Peter", "James", "John", "Joseph", "Samuel", "David", "Daniel",
           "Victor", "Eric", "Felix", "George", "Ian", "Moses", "Paul", "Stephen", "Wycliffe", "Otieno", "Kiprono",
           "Mwangi", "Kamau", "Omondi", "Juma", "Hassan", "Ali", "Kibet", "Cheruiyot", "Emmanuel", "Isaac", "Martin"]
GIVEN_F = ["Grace", "Faith", "Mercy", "Joy", "Esther", "Mary", "Ann", "Jane", "Lucy", "Sharon", "Caroline", "Purity",
           "Brenda", "Diana", "Eunice", "Agnes", "Irene", "Winnie", "Akinyi", "Atieno", "Wanjiru", "Njeri", "Chebet",
           "Jepkosgei", "Amina", "Fatuma", "Halima", "Naliaka", "Nekesa", "Wairimu", "Rose", "Beatrice", "Lilian"]
FAMILY = ["Kamau", "Mwangi", "Otieno", "Odhiambo", "Wanjiku", "Kiprop", "Koech", "Mutua", "Musyoka", "Njoroge",
          "Ochieng", "Achieng", "Kariuki", "Gitau", "Wafula", "Barasa", "Wekesa", "Simiyu", "Chebet", "Rotich",
          "Mohamed", "Abdi", "Omar", "Kimani", "Ndungu", "Maina", "Owino", "Onyango", "Kirui", "Langat", "Mbugua",
          "Nyambura", "Waweru", "Ngugi", "Juma", "Mwakio", "Mwende", "Kioko", "Muthoni", "Okoth"]

STAFF = [
    ("Dr", "Amina", "Hassan", "female", "Clinician", "OPD"),
    ("Dr", "Brian", "Otieno", "male", "Clinician", "OPD"),
    ("Dr", "Wanjiru", "Kamau", "female", "Clinician", "MAT"),
    ("Dr", "Kevin", "Kiprop", "male", "Clinician", "EMR"),
    ("Dr", "Faith", "Njoroge", "female", "Clinician", "DEN"),
    ("Nurse", "Grace", "Achieng", "female", "Nurse", "Triage"),
    ("Nurse", "Mercy", "Wekesa", "female", "Nurse", "Triage"),
    ("Nurse", "Dennis", "Mutua", "male", "Nurse", "EMR"),
    ("", "Lucy", "Wanjiku", "female", "Receptionist", "Reception"),
    ("", "Collins", "Ochieng", "male", "Receptionist", "Reception"),
    ("", "Esther", "Chebet", "female", "Lab Technician", "LAB"),
    ("", "Samuel", "Barasa", "male", "Lab Technician", "LAB"),
    ("", "Diana", "Musyoka", "female", "Pharmacist", "PHA"),
    ("", "Peter", "Gitau", "male", "Pharmacist", "PHA"),
    ("", "Irene", "Rotich", "female", "Cashier", "BIL"),
    ("", "Joseph", "Mbugua", "male", "Hospital Administrator", "Administration"),
]

_portraits = {"male": list(range(60)), "female": list(range(60))}
random.shuffle(_portraits["male"])
random.shuffle(_portraits["female"])


def portrait(sex):
    pool = _portraits[sex]
    return f"portrait-{'men' if sex == 'male' else 'women'}-{pool.pop() if pool else random.randint(0, 59)}"


def seed_staff(roles, depts):
    print("· staff accounts")
    existing = {u["username"]: u for u in (api("GET", "/admin/users", params={"per_page": 100}) or {}).get("data", [])}
    users = []
    for title, given, family, sex, role, dept in STAFF:
        username = f"{given.lower()}.{family.lower()}"
        u = existing.get(username)
        if not u:
            u = api("POST", "/admin/users/full", {
                "given_name": given, "family_name": family, "salutation": title, "sex": sex,
                "email": f"{username}@tumaini.health", "primary_phone": phone(), "username": username,
                "password": STAFF_PASSWORD, "role_id": roles.get(role), "department_id": depts.get(dept),
            })
            if not u:
                continue
            bump("staff")
            upload("persons", u["person_id"], portrait(sex), "avatar", primary=True)
        users.append({**u, "role": role})
    if len(users) > 9:  # a couple of realistic account states for the admin screens
        sql("update users set failed_login_attempts = 5, locked_until = now() + interval '25 minutes' where id = %s",
            users[9]["id"])
        sql("update users set is_active = false where id = %s", users[7]["id"])
    return users


# ── Inventory: drugs (from Drug concepts), equipment, orderables ────────────

DRUG_FORMS = {
    # concept name → (strength, dosage form, unit, therapeutic class, image, unit price KES)
    "Acetaminophen": ("500 mg", "Tablet", "tablets", "Analgesic", "acetaminophen", 5),
    "Ibuprofen": ("400 mg", "Tablet", "tablets", "NSAID", "ibuprofen", 8),
    "Amoxicillin": ("500 mg", "Capsule", "capsules", "Antibiotic", "amoxicillin", 12),
    "Doxycycline": ("100 mg", "Capsule", "capsules", "Antibiotic", "doxycycline", 15),
    "Metronidazole": ("400 mg", "Tablet", "tablets", "Antibiotic", "metronidazole", 6),
    "Ceftriaxone": ("1 g", "Injection", "vials", "Antibiotic", "ceftriaxone", 350),
    "Cefuroxime": ("500 mg", "Tablet", "tablets", "Antibiotic", "cefixime", 45),
    "Cefixime": ("200 mg", "Tablet", "tablets", "Antibiotic", "cefixime", 40),
    "Penicillin": ("5 MU", "Injection", "vials", "Antibiotic", "penicillin", 120),
    "Streptomycin": ("1 g", "Injection", "vials", "Anti-TB", "streptomycin", 180),
    "Sulfamethoxazole / trimethoprim": ("960 mg", "Tablet", "tablets", "Antibiotic", "cotrimoxazole", 4),
    "Albendazole": ("400 mg", "Tablet", "tablets", "Anthelmintic", "albendazole", 20),
    "Ivermectin": ("6 mg", "Tablet", "tablets", "Anthelmintic", "ivermectin", 25),
    "Praziquantel": ("600 mg", "Tablet", "tablets", "Anthelmintic", "nevirapine", 30),
    "Cetirizine": ("10 mg", "Tablet", "tablets", "Antihistamine", "cetirizine", 6),
    "Chloroquine": ("250 mg", "Tablet", "tablets", "Antimalarial", "chloroquine", 5),
    "Quinine": ("300 mg", "Tablet", "tablets", "Antimalarial", "metronidazole", 10),
    "Artesunate": ("60 mg", "Injection", "vials", "Antimalarial", "penicillin", 420),
    "Mefloquine": ("250 mg", "Tablet", "tablets", "Antimalarial", "acetaminophen", 35),
    "Medroxyprogesterone acetate": ("150 mg/ml", "Injection", "vials", "Contraceptive", "medroxyprogesterone", 100),
    "Efavirenz / lamivudine / tenofovir disoproxil": ("600/300/300 mg", "Tablet", "tablets", "Antiretroviral", "arv-bottle", 0),
    "Abacavir / dolutegravir / lamivudine": ("600/50/300 mg", "Tablet", "tablets", "Antiretroviral", "efavirenz", 0),
    "Lamivudine / tenofovir disoproxil": ("300/300 mg", "Tablet", "tablets", "Antiretroviral", "tenofovir", 0),
    "Lopinavir / ritonavir": ("200/50 mg", "Tablet", "tablets", "Antiretroviral", "lopinavir", 0),
    "Isoniazid": ("300 mg", "Tablet", "tablets", "Anti-TB", "cotrimoxazole", 2),
    "Rifampicin isoniazid pyrazinamide and ethambutol": ("150/75/400/275 mg", "Tablet", "tablets", "Anti-TB", "ibuprofen", 0),
}
FORM_IMAGES = {"Tablet": "acetaminophen", "Capsule": "amoxicillin", "Injection": "penicillin"}
ARV_HINTS = ("vir", "vudine", "abacavir", "lamivudine", "tenofovir", "efavirenz", "emtricitabine", "antiretroviral")

EQUIPMENT = [
    # name, code, category, department, unit, reorder level, quantity, images
    ("Wheelchair, standard", "EQ-WHC-01", "equipment", "Administration", "units", 2, 8, ["wheelchair", "wheelchair-2"]),
    ("Crutches, adjustable (pair)", "EQ-CRT-01", "equipment", "Administration", "pairs", 4, 12, ["crutches"]),
    ("Hospital bed, manual 3-crank", "EQ-BED-01", "equipment", "Administration", "units", 2, 24, ["hospital-bed"]),
    ("Stretcher trolley", "EQ-STR-01", "equipment", "EMR", "units", 1, 3, ["stretcher"]),
    ("Stethoscope, dual head", "EQ-STH-01", "equipment", "OPD", "units", 5, 18, ["stethoscope"]),
    ("Blood pressure monitor, digital", "EQ-BPM-01", "equipment", "Triage", "units", 3, 9, ["bp-monitor", "bp-monitor-2"]),
    ("Thermometer, digital", "EQ-THM-01", "equipment", "Triage", "units", 10, 7, ["thermometer"]),
    ("Pulse oximeter, fingertip", "EQ-SPO-01", "equipment", "Triage", "units", 6, 14, ["pulse-oximeter"]),
    ("Glucometer", "EQ-GLU-01", "equipment", "LAB", "units", 3, 6, ["glucometer"]),
    ("Weighing scale, digital", "EQ-WSC-01", "equipment", "Triage", "units", 2, 4, ["weighing-scale"]),
    ("Baby weighing scale", "EQ-BSC-01", "equipment", "MAT", "units", 1, 3, ["baby-scale"]),
    ("Oxygen cylinder, size J", "EQ-OXY-01", "equipment", "EMR", "cylinders", 6, 4, ["oxygen-cylinder"]),
    ("Oxygen concentrator, 10 L", "EQ-OXC-01", "equipment", "EMR", "units", 1, 2, ["oxygen-concentrator"]),
    ("Nebulizer machine", "EQ-NEB-01", "equipment", "EMR", "units", 2, 5, ["nebulizer"]),
    ("Suction machine, portable", "EQ-SUC-01", "equipment", "EMR", "units", 1, 2, ["suction-machine"]),
    ("Infusion pump", "EQ-INF-01", "equipment", "EMR", "units", 2, 6, ["infusion-pump"]),
    ("Defibrillator (AED)", "EQ-AED-01", "equipment", "EMR", "units", 1, 2, ["defibrillator"]),
    ("ECG machine, 12-lead", "EQ-ECG-01", "equipment", "OPD", "units", 1, 2, ["ecg-machine"]),
    ("Patient monitor, multiparameter", "EQ-PMN-01", "equipment", "EMR", "units", 2, 5, ["patient-monitor"]),
    ("Microscope, binocular", "EQ-MIC-01", "equipment", "LAB", "units", 1, 4, ["microscope"]),
    ("Centrifuge, benchtop", "EQ-CEN-01", "equipment", "LAB", "units", 1, 2, ["centrifuge"]),
    ("Autoclave, 24 L", "EQ-AUT-01", "equipment", "Administration", "units", 1, 1, ["autoclave"]),
    ("Ultrasound machine", "EQ-USG-01", "equipment", "RAD", "units", 1, 1, ["ultrasound"]),
    ("X-ray machine, digital", "EQ-XRY-01", "equipment", "RAD", "units", 1, 1, ["xray-machine"]),
    ("MRI scanner, 1.5 T", "EQ-MRI-01", "equipment", "RAD", "units", 1, 1, ["mri"]),
    ("CT scanner, 64-slice", "EQ-CT-01", "equipment", "RAD", "units", 1, 1, ["ct"]),
    ("Dental chair unit", "EQ-DEN-01", "equipment", "DEN", "units", 1, 2, ["dental-chair"]),
    ("Syringe, 5 ml disposable", "CS-SYR-05", "supply", "PHA", "pieces", 500, 2400, ["syringe", "syringes-box"]),
    ("Examination gloves, nitrile (M)", "CS-GLV-M", "supply", "Administration", "boxes", 40, 18, ["gloves", "gloves-2"]),
    ("IV giving set", "CS-IVS-01", "supply", "EMR", "pieces", 100, 340, ["iv-set"]),
    ("IV cannula, 20G", "CS-CAN-20", "supply", "EMR", "pieces", 200, 150, ["cannula"]),
    ("Surgical face mask (box of 50)", "CS-MSK-01", "supply", "Administration", "boxes", 30, 85, ["face-mask"]),
    ("Gauze swabs, sterile", "CS-GAU-01", "supply", "OPD", "packs", 100, 420, ["gauze"]),
    ("Crepe bandage, 10 cm", "CS-BND-10", "supply", "OPD", "rolls", 50, 36, ["bandage"]),
    ("Vacutainer tubes, EDTA", "CS-VAC-01", "supply", "LAB", "pieces", 300, 900, ["test-tubes"]),
    ("Malaria RDT kit", "CS-RDT-01", "supply", "LAB", "tests", 100, 60, ["rdt"]),
    ("Urinalysis strips (100)", "CS-URS-01", "supply", "LAB", "bottles", 10, 22, ["urine-strips"]),
    ("First aid kit", "CS-FAK-01", "supply", "EMR", "kits", 5, 9, ["first-aid"]),
]

LAB_PRICES = {"Complete blood count": 800, "Malarial smear": 300, "Rapid test for malaria": 250, "Serum electrolytes": 1500,
              "Serum creatinine (umol/L)": 600, "Serum glucose": 300, "Urinalysis order": 400, "Urine pregnancy test": 300,
              "Widal test": 500, "VDRL": 400, "Blood typing": 500, "Haemoglobin": 300, "Brucella test": 600,
              "Erythrocyte sedimentation rate": 400, "Stool for ova and cysts, qualitative": 350,
              "Finger stick blood glucose": 200, "HIV viral load": 0, "CD4 count": 0, "Sputum for acid fast bacilli": 0}
ORDERABLE_IMAGES = {"X-ray, chest": "xray-chest", "Computed tomography scan, head": "ct-head", "Electroencephalogram": "eeg",
                    "Malarial smear": "malaria-smear", "Malaria smear, qualitative": "malaria-smear",
                    "Complete blood count": "blood-draw", "Rapid test for malaria": "rdt", "Urinalysis order": "urine-strips",
                    "Sputum for acid fast bacilli": "sputum", "Hepatitis B vaccination": "vaccination",
                    "Polio vaccination, oral": "vaccination", "Serum electrolytes": "lab-bench"}
COMMON_LABS = ["Complete blood count", "Malarial smear", "Rapid test for malaria", "Urinalysis order",
               "Serum glucose", "Widal test", "Haemoglobin", "Serum electrolytes"]


def concepts_by_class(*classes):
    return sql("""select co.id, co.uuid, cn.name, cc.name from concepts co
                  join concept_classes cc on cc.id = co.concept_class_id
                  join concept_names cn on cn.concept_id = co.id and cn.locale = 'en' and cn.locale_preferred
                  where cc.name = any(%s) and not co.retired order by cn.name""", list(classes))


def iso_day(days):
    return (TODAY + dt.timedelta(days=days)).date().isoformat() + "T00:00:00Z"


def seed_inventory(depts):
    print("· drugs (from Drug concepts), equipment, orderables")
    items = {i["item_code"]: i for i in (api("GET", "/inventory/items", params={"per_page": 200}) or {}).get("data", [])}
    drugs = []
    for cid, _uuid, name, _ in concepts_by_class("Drug"):
        if name.lower().startswith(("other ", "unknown ")):
            continue
        strength, form, unit, tclass, img, price = DRUG_FORMS.get(name, (None, None, None, None, None, None))
        if form is None:
            vaccine = "vaccin" in name.lower() or "pneumovax" in name.lower()
            form, unit = ("Injection", "vials") if vaccine else ("Tablet", "tablets")
            tclass = "Vaccine" if vaccine else ("Antiretroviral" if any(h in name.lower() for h in ARV_HINTS) else "General")
            img = "vaccine-vial" if vaccine else ("arv-bottle" if tclass == "Antiretroviral" else None)
            price = 0 if tclass in ("Vaccine", "Antiretroviral") else random.choice([5, 8, 12, 20])
        code = f"DRG-{cid}"
        reorder = random.choice([100, 200, 300])
        qty = random.choice([reorder * 4, reorder * 3, reorder * 6, int(reorder * 0.6), reorder * 5])
        item = items.get(code)
        if not item:
            item = api("POST", "/inventory/items", {
                "item_name": " ".join(x for x in (name, strength, f"{form.lower()}s") if x),
                "item_code": code, "department_id": depts.get("PHA"), "category": "drug", "concept_id": cid,
                "unit_of_measure": unit, "reorder_level": reorder, "initial_quantity": qty,
                "initial_batch_number": f"B{random.randint(10000, 99999)}",
                "initial_expiry_date": iso_day(random.choice([400, 520, 700, 21, 640, 300])),
                "drug": {"concept_id": cid, "generic_name": name, "strength": strength, "dosage_form": form,
                         "therapeutic_class": tclass},
            })
            if not item:
                continue
            bump("drugs")
            image = img or FORM_IMAGES.get(form, "acetaminophen")
            upload("inventory_items", item["id"], image, "gallery", caption=f"{name} — {form.lower()}", primary=True)
            if item.get("drug_id"):
                upload("drugs", item["drug_id"], image, "gallery", primary=True)
            if random.random() < 0.5:
                api("POST", f"/inventory/items/{item['id']}/batches", {
                    "inventory_item_id": item["id"], "batch_number": f"B{random.randint(10000, 99999)}",
                    "quantity": reorder * 2, "expiry_date": iso_day(random.choice([15, 25, 180, 365]))})
        drugs.append({"concept_id": cid, "name": name, "item_id": item["id"], "drug_id": item.get("drug_id"),
                      "price": price, "tclass": tclass})

    for name, code, cat, dept, unit, reorder, qty, images in EQUIPMENT:
        if code in items:
            continue
        item = api("POST", "/inventory/items", {
            "item_name": name, "item_code": code, "department_id": depts.get(dept) or depts.get("OPD"),
            "category": cat, "unit_of_measure": unit, "reorder_level": reorder, "initial_quantity": qty,
            "initial_batch_number": f"E{random.randint(1000, 9999)}",
        })
        if not item:
            continue
        bump("equipment")
        for i, key in enumerate(images):
            upload("inventory_items", item["id"], key, "gallery", primary=i == 0)

    have = {o["code"] for o in (api("GET", "/inventory/orderables", params={"per_page": 300}) or {}).get("data", [])}
    catalog = {"lab": [], "rad": [], "proc": []}
    for cid, _uuid, name, cls in concepts_by_class("Test", "LabSet", "Misc Order", "Radiology/Imaging Procedure", "Procedure"):
        if name.startswith("Inpatient"):
            continue
        if cls == "Radiology/Imaging Procedure":
            dept, bucket, price = "RAD", "rad", 2500 if "X-ray" in name else 12000
        elif cls == "Procedure":
            vaccine = "vaccin" in name.lower()
            dept, bucket, price = ("MAT" if vaccine else "OPD"), "proc", 0 if vaccine else 3500
        else:
            dept, bucket, price = "LAB", "lab", LAB_PRICES.get(name, random.choice([300, 450, 600, 800]))
        code = f"{bucket.upper()}-{cid}"
        if code not in have:
            o = api("POST", "/inventory/orderables", {"concept_id": cid, "department_id": depts.get(dept), "code": code,
                                                       "price": price, "is_panel": cls == "LabSet"})
            if o:
                bump("orderables")
                if name in ORDERABLE_IMAGES:
                    upload("orderables", o["id"], ORDERABLE_IMAGES[name], "gallery", primary=True)
        catalog[bucket].append({"concept_id": cid, "name": name, "dept": depts.get(dept), "code": code})
    for d in drugs:
        code = f"DRUG-{d['concept_id']}"
        if code not in have:
            api("POST", "/inventory/orderables", {"concept_id": d["concept_id"], "department_id": depts.get("PHA"),
                                                   "code": code, "price": d["price"], "inventory_item_id": d["item_id"]})
    by_code = {o["code"]: o["id"] for o in (api("GET", "/inventory/orderables", params={"per_page": 300}) or {}).get("data", [])}
    for bucket in catalog.values():
        for o in bucket:
            o["id"] = by_code.get(o["code"])
    for d in drugs:
        d["orderable_id"] = by_code.get(f"DRUG-{d['concept_id']}")
    # Weight the everyday tests so worklists look like a real lab's.
    catalog["lab"] = [o for o in catalog["lab"] if o["id"]]
    common = [o for o in catalog["lab"] if o["name"] in COMMON_LABS]
    catalog["lab_weighted"] = common * 4 + catalog["lab"]
    return drugs, catalog


# ── Patients ────────────────────────────────────────────────────────────────

def existing_patients():
    """Patients a previous run registered (through the API key, so created_by
    is the system user) — reused so a re-run doesn't double the registry."""
    rows = sql("""select p.id, pe.given_name, pe.family_name, pe.sex::text, p.created_at, pe.birthdate
                  from patients p join persons pe on pe.id = p.id
                  where not p.voided and p.created_by = '00000000-0000-0000-0000-000000000000'""")
    out = []
    for pid, given, family, sex, created, birth in rows:
        age_days = (TODAY.date() - birth).days if birth else 12000
        out.append({"id": str(pid), "given": given, "family": family, "sex": sex,
                    "reg_day": (created.astimezone(NOW.tzinfo).date() - TODAY.date()).days, "age_days": age_days})
    return out


def seed_patients(n=130):
    reuse = existing_patients()
    if len(reuse) >= n // 2:
        print(f"· reusing {len(reuse)} demo patients")
        return reuse
    print(f"· {n} patients")
    out = []
    for _ in range(n):
        sex = random.choice(["male", "female"])
        given = random.choice(GIVEN_M if sex == "male" else GIVEN_F)
        family = random.choice(FAMILY)
        age_days = random.choice([random.randint(200, 4000), random.randint(6600, 20000), random.randint(9000, 27000)])
        p = api("POST", "/patients/", {
            "given_name": given, "family_name": family, "sex": sex,
            "birthdate": (TODAY - dt.timedelta(days=age_days)).date().isoformat(),
            "middle_name": random.choice(["", "", random.choice(FAMILY)]),
            "blood_group": random.choice(["A+", "B+", "O+", "O+", "AB+", "O-", "A-", None]),
            "primary_phone": phone(),
            "email": f"{given.lower()}.{family.lower()}{random.randint(1, 99)}@example.com" if random.random() < 0.4 else "",
        })
        if not p:
            continue
        bump("patients")
        pid = p["id"]
        adult = age_days > 6570
        api("POST", f"/patients/{pid}/identifiers", {
            "identifier_type": "National ID" if adult else "Birth Certificate",
            "identifier": str(random.randint(20000000, 39999999) if adult else random.randint(1000000, 9999999)),
            "preferred": True})
        if random.random() < 0.62:
            upload("persons", pid, portrait(sex), "avatar", primary=True)
        if random.random() < 0.45:
            ksex = random.choice(["male", "female"])
            api("POST", f"/persons/{pid}/next-of-kin", {
                "given_name": random.choice(GIVEN_M if ksex == "male" else GIVEN_F), "family_name": family,
                "primary_phone": phone(), "is_emergency_contact": True, "sex": ksex})
        reg_day = max(-90, -int(abs(random.gauss(0, 35)))) if random.random() < 0.85 else -random.randint(0, 6)
        reg_at = at(reg_day, random.uniform(7.5, 17))
        sql("update patients set created_at = %s where id = %s", reg_at, pid)
        sql("update persons set created_at = %s where id = %s", reg_at, pid)
        out.append({"id": pid, "given": given, "family": family, "sex": sex, "reg_day": reg_day, "age_days": age_days})
    return out


# ── Activity: visits, encounters, vitals, diagnoses, orders, bills ──────────

DIAGNOSES = ["Malaria, uncomplicated", "Upper respiratory tract infection", "Acute gastroenteritis", "Hypertension",
             "Type 2 diabetes mellitus", "Urinary tract infection", "Pneumonia", "Typhoid fever", "Peptic ulcer disease",
             "Allergic rhinitis", "Skin and soft tissue infection", "Asthma, acute exacerbation", "Dental caries",
             "Antenatal care, normal pregnancy", "Musculoskeletal back pain", "Conjunctivitis", "Anaemia",
             "Brucellosis", "Tonsillitis", "Otitis media"]
COMPLAINTS = ["Fever and headache for three days", "Cough and runny nose", "Abdominal pain and diarrhoea",
              "Dizziness, known hypertensive", "Follow-up of blood sugar", "Painful urination", "Chest pain on breathing",
              "Fever, joint pains", "Epigastric pain", "Toothache", "Antenatal visit", "Lower back pain", "Rash"]
DOSING = ["1 tab TDS", "1 tab BD", "2 tabs stat", "1 cap TDS", "1 tab OD"]


def vitals(age_days):
    adult = age_days > 6000
    v = lambda uuid, val: {"concept_uuid": uuid, "value": val}  # noqa: E731
    return [
        v("5088AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", round(random.uniform(36.2, 39.4), 1)),
        v("5087AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", random.randint(64, 118)),
        v("5242AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", random.randint(14, 28)),
        v("5092AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", random.randint(92, 100)),
        v("5085AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", random.randint(104, 168) if adult else random.randint(90, 110)),
        v("5086AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", random.randint(64, 104) if adult else random.randint(55, 72)),
        v("5089AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", round(random.uniform(52, 98) if adult else random.uniform(8, 35), 1)),
        v("5090AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", random.randint(150, 188) if adult else random.randint(70, 140)),
    ]


def order(p, enc, orderable_id, concept_id, dept, instructions, **extra):
    return api("POST", "/orders/", {"patient_id": p["id"], "encounter_id": enc["id"], "orderable_id": orderable_id,
                                    "concept_id": concept_id, "department_id": dept, "instructions": instructions, **extra})


def seed_activity(patients, drugs, catalog, depts, days=60):
    print(f"· {days} days of visits")
    clinical = [depts.get(c) for c in ("OPD", "OPD", "OPD", "EMR", "MAT", "DEN") if depts.get(c)]
    triage_id = depts.get("Triage") or depts.get("OPD")
    rx = [d for d in drugs if d["drug_id"] and d["orderable_id"] and d["tclass"] not in ("Antiretroviral", "Vaccine")]
    for day in range(-days + 1, 1):
        weekday = (TODAY + dt.timedelta(days=day)).weekday()
        n = random.randint(7, 12) if weekday < 5 else random.randint(3, 6)
        n = int(n * (1 + (day + days) / days * 0.35))  # gentle growth so period-on-period change moves
        eligible = [p for p in patients if p["reg_day"] <= day]
        for p in random.sample(eligible, min(n, len(eligible))):
            start = at(day, random.uniform(7.5, 16.5)) if day < 0 else NOW - dt.timedelta(minutes=random.randint(8, 420))
            dept = random.choice(clinical)
            v = api("POST", "/visits/", {"patient_id": p["id"], "department_id": dept,
                                         "payment_type": random.choice(["cash", "cash", "mpesa", "mpesa", "sha", "private_insurance"])})
            if not v:
                continue
            bump("visits")
            enc = api("POST", f"/visits/{v['id']}/encounters", {"department_id": dept, "chief_complaint": random.choice(COMPLAINTS)})
            if not enc:
                continue
            api("POST", f"/encounters/{enc['id']}/vitals", {"observations": vitals(p["age_days"])})
            api("POST", f"/encounters/{enc['id']}/diagnoses", {
                "diagnosis_non_coded": random.choice(DIAGNOSES), "certainty": random.choice(["confirmed", "provisional"]),
                "severity": random.choice(["mild", "moderate", "moderate", "severe"])})
            orders = []
            for _ in range(random.choice([0, 1, 1, 2])):
                lab = random.choice(catalog["lab_weighted"])
                o = order(p, enc, lab["id"], lab["concept_id"], lab["dept"], lab["name"],
                          priority=random.choice(["not_urgent", "not_urgent", "urgent"]))
                if o:
                    orders.append(o)
            if random.random() < 0.12:
                rad = random.choice([r for r in catalog["rad"] if r.get("id")] or [None])
                if rad and (o := order(p, enc, rad["id"], rad["concept_id"], rad["dept"], rad["name"])):
                    orders.append(o)
            for _ in range(random.choice([1, 1, 2])):
                d = random.choice(rx)
                o = order(p, enc, d["orderable_id"], d["concept_id"], depts.get("PHA"), f"{d['name']} — {random.choice(DOSING)}",
                          drug_order={"drug_id": d["drug_id"], "dose": random.choice([1, 2]),
                                      "frequency": random.choice(["TDS", "BD", "OD"]), "duration": random.choice([3, 5, 7]),
                                      "quantity": random.choice([10, 15, 21, 30]),
                                      "dosing_instructions": random.choice(["After meals", "Before meals", "With plenty of water"])})
                if o:
                    orders.append(o)
            bump("orders", len(orders))

            sql("update visits set date_started = %s, created_at = %s where id = %s", start, start, v["id"])
            sql("update encounters set encounter_datetime = %s, created_at = %s where id = %s", start + dt.timedelta(minutes=5), start, enc["id"])
            sql("update obs set obs_datetime = %s, created_at = %s where encounter_id = %s", start + dt.timedelta(minutes=8), start, enc["id"])
            sql("update encounter_diagnosis set diagnosed_at = %s, created_at = %s where encounter_id = %s", start + dt.timedelta(minutes=20), start, enc["id"])
            sql("update orders set date_activated = %s, created_at = %s where encounter_id = %s", start + dt.timedelta(minutes=25), start, enc["id"])

            for o in orders:
                if day < -1:
                    status = random.choice(["completed"] * 8 + ["cancelled"])
                elif day == -1:
                    status = random.choice(["completed", "completed", "in_progress"])
                else:
                    status = random.choice(["ordered", "ordered", "in_progress", "completed"])
                if status == "ordered":
                    continue
                api("PUT", f"/orders/{o['id']}", {"status": "in_progress"})
                if status != "in_progress":
                    api("PUT", f"/orders/{o['id']}", {"status": status})
                if status == "completed":
                    sql("update orders set date_fulfilled = %s where id = %s", start + dt.timedelta(hours=random.uniform(0.5, 3)), o["id"])

            if day < 0 or random.random() < 0.5:
                bill = api("POST", "/billing/bills", {"visit_id": v["id"]}) or {}
                bill = bill.get("bill", bill)
                if bill.get("id"):
                    bump("bills")
                    total = float(bill.get("total_amount") or 0)
                    pays = random.random() < (0.86 if day < -2 else 0.5)
                    if total > 0 and pays:
                        amount = total if random.random() < 0.85 else round(total * random.uniform(0.3, 0.7))
                        api("POST", f"/billing/bills/{bill['id']}/payments", {"provider": "cash", "amount": amount})
                        bump("payments")
                    sql("update bills set created_at = %s where id = %s", start + dt.timedelta(minutes=40), bill["id"])

            if day < 0:
                api("PUT", f"/visits/{v['id']}", {"status": "closed"})
                sql("update visits set date_stopped = %s where id = %s", start + dt.timedelta(hours=random.uniform(1, 4)), v["id"])
            else:
                q = api("POST", f"/patients/{p['id']}/queue", {
                    "visit_id": v["id"], "service": random.choice(["triage", "triage", "consultation", "lab", "pharmacy"]),
                    "department_id": triage_id, "priority": random.choice(["not_urgent"] * 5 + ["urgent"] * 3 + ["emergency"])})
                if q and q.get("id"):
                    sql("update patient_queues set created_at = %s, ticket_number = %s where id = %s",
                        start, f"T-{random.randint(100, 999)}", q["id"])
                    bump("queue")


def minimal_pdf(text: str) -> bytes:
    stream = f"BT /F1 18 Tf 72 720 Td ({text}) Tj ET".encode()
    objs = [b"<< /Type /Catalog /Pages 2 0 R >>", b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
            b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
            b"<< /Length %d >>stream\n" % len(stream) + stream + b"\nendstream",
            b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"]
    out, offsets = b"%PDF-1.4\n", []
    for i, o in enumerate(objs, 1):
        offsets.append(len(out))
        out += b"%d 0 obj\n" % i + o + b"\nendobj\n"
    xref = len(out)
    out += b"xref\n0 %d\n0000000000 65535 f \n" % (len(objs) + 1)
    out += b"".join(b"%010d 00000 n \n" % off for off in offsets)
    out += b"trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF" % (len(objs) + 1, xref)
    return out


def seed_clinical_extras(patients):
    print("· allergies, conditions, notes, documents")
    allergens = [("drug", "Penicillin", "Rash"), ("drug", "Sulfonamides", "Hives"), ("food", "Peanuts", "Swelling"),
                 ("drug", "Aspirin", "Wheezing"), ("environment", "Dust mites", "Sneezing"), ("food", "Shellfish", "Vomiting")]
    conditions = ["Hypertension", "Type 2 diabetes mellitus", "Asthma", "HIV infection, on ART", "Sickle cell disease",
                  "Epilepsy", "Chronic kidney disease, stage 3", "Hypothyroidism"]
    for p in random.sample(patients, min(28, len(patients))):
        cat, allergen, reaction = random.choice(allergens)
        if api("POST", f"/patients/{p['id']}/allergies", {"category": cat, "allergen_non_coded": allergen,
                                                           "reaction_non_coded": reaction,
                                                           "severity": random.choice(["mild", "moderate", "severe"])}):
            bump("allergies")
    for p in random.sample(patients, min(36, len(patients))):
        if api("POST", f"/patients/{p['id']}/conditions", {
            "condition_non_coded": random.choice(conditions), "clinical_status": random.choice(["active", "active", "resolved"]),
            "severity": random.choice(["mild", "moderate"]),
            "onset_date": (TODAY - dt.timedelta(days=random.randint(60, 2000))).date().isoformat()}):
            bump("conditions")
    doc_type = sql("""select co.uuid from concepts co join concept_names cn on cn.concept_id = co.id and cn.locale_preferred
                      where cn.name = 'Problem list' limit 1""") or sql("select uuid from concepts order by id limit 1")
    notes = [
        ("Discharge summary", "Admitted with severe malaria, treated with IV artesunate then oral ACT. Afebrile for 48 h and tolerating feeds.", "Complete the ACT course; review in one week."),
        ("Referral letter", "Referred to Kenyatta National Hospital for echocardiography — new murmur and exertional dyspnoea.", "Urgent cardiology review."),
        ("Clinic note", "Blood pressure well controlled on amlodipine 10 mg. No headaches or chest pain. Adherent to treatment.", "Continue the current regimen; recheck in 3 months."),
        ("Radiology report", "Chest X-ray: right lower lobe consolidation, no effusion. Heart size normal.", "Consistent with pneumonia; correlate clinically."),
        ("Antenatal visit", "G2P1 at 28 weeks. Fundal height appropriate, fetal heart 144 bpm. Haemoglobin 11.2 g/dL.", "Iron and folate; next visit in 4 weeks."),
    ]
    for p in random.sample(patients, min(30, len(patients))):
        title, body, rec = random.choice(notes)
        d = api("POST", f"/patients/{p['id']}/documents", {"concept_type_uuid": doc_type[0][0], "title": title,
                                                            "body": body, "recommendation": rec})
        if not d:
            continue
        bump("notes")
        if random.random() < 0.6:
            api("PUT", f"/documents/{d['id']}", {"status": "final"})
        if "X-ray" in body:
            upload("clinical_documents", d["id"], "xray-chest", "attachment", caption="PA chest film")
    for p in random.sample(patients, min(14, len(patients))):
        upload("patients", p["id"], "referral", "document", name=f"referral-{p['family'].lower()}.pdf",
               mime="application/pdf", data=minimal_pdf(f"Referral letter: {p['given']} {p['family']}"))
        upload("patients", p["id"], "lab-bench", "gallery", caption="Wound on admission")


def seed_appointments(patients, depts):
    print("· appointments")
    clinical = [depts.get(c) for c in ("OPD", "OPD", "MAT", "DEN", "RAD") if depts.get(c)]
    hours = [8, 8.5, 9, 9.25, 9.5, 10, 10.5, 11, 11.5, 12, 14, 14.5, 15, 15.5, 16]
    for _ in range(170):
        p = random.choice(patients)
        day = random.choice(list(range(-30, 22)) + [0] * 12 + [1] * 6 + [2] * 4)
        when = at(day, random.choice(hours))
        a = api("POST", "/appointments/", {"patient_id": p["id"], "department_id": random.choice(clinical),
                                           "scheduled_at": when.isoformat(), "duration_mins": random.choice([15, 30, 30, 45, 60]),
                                           "booking_origin": random.choice(["front_desk", "phone", "follow_up"])})
        if not a:
            continue
        bump("appointments")
        if day < 0:
            status = random.choice(["completed"] * 7 + ["cancelled"] * 2 + ["scheduled"])
        elif day == 0:
            status = "completed" if when < NOW - dt.timedelta(hours=1) else random.choice(["scheduled", "scheduled", "ongoing"])
        else:
            status = random.choice(["scheduled"] * 8 + ["rescheduled"] * 2)
        sql("update appointments set status = %s, created_at = %s where id = %s",
            status, when - dt.timedelta(days=random.randint(1, 14)), a["id"])


def seed_notifications(staff):
    print("· notifications")
    templates = [
        ("lab.result", "Lab result ready", "CBC for {p} is ready to review.", "orders"),
        ("lab.critical", "Critical lab value", "Haemoglobin 6.1 g/dL for {p} — review now.", "laboratory"),
        ("queue.emergency", "Emergency in triage", "{p} was triaged as an emergency.", "triage"),
        ("appointment.booked", "Appointment booked", "{p} booked for tomorrow at 10:30.", "appointments"),
        ("appointment.cancelled", "Appointment cancelled", "{p} cancelled their 14:00 review.", "appointments"),
        ("bill.paid", "Payment received", "KES {n} received from {p} via M-Pesa.", "billing"),
        ("inventory.low_stock", "Low stock", "Amoxicillin 500 mg capsules is below its reorder level.", "inventory"),
        ("inventory.expiry", "Batch expiring", "Batch B{n} of Ceftriaxone 1 g expires in 21 days.", "inventory"),
        ("system.backup", "Nightly backup finished", "Database backup completed in 42 s.", "admin"),
    ]
    people = {u["person_id"] for u in staff if u.get("person_id")}
    people.update(r[0] for r in sql("select person_id from users where not retired and id <> '00000000-0000-0000-0000-000000000000'"))
    names = [f"{random.choice(GIVEN_M + GIVEN_F)} {random.choice(FAMILY)}" for _ in range(40)]
    for _ in range(46):
        ntype, title, body, module = random.choice(templates)
        created = NOW - dt.timedelta(minutes=random.randint(3, 60 * 24 * 5))
        nid = sql("""insert into notifications (id, notification_type, title, body, payload, created_at)
                     values (gen_random_uuid(), %s, %s, %s, %s, %s) returning id""",
                  ntype, title, body.format(p=random.choice(names), n=random.randint(800, 9500)),
                  json.dumps({"action": {"actionType": "navigate", "module": module}}), created)[0][0]
        for person in people:
            read = random.random() < (0.75 if created < NOW - dt.timedelta(days=1) else 0.25)
            sql("""insert into notification_targets (id, notification_id, person_id, is_read, read_at, created_at)
                   values (gen_random_uuid(), %s, %s, %s, %s, %s)""", nid, person, read, created if read else None, created)
        bump("notifications")


def main():
    if not api("GET", "/admin/installation"):
        sys.exit("server not reachable, or the API key was rejected")
    depts = seed_reference()
    roles = seed_roles()
    staff = seed_staff(roles, depts)
    drugs, catalog = seed_inventory(depts)
    patients = seed_patients()
    seed_activity(patients, drugs, catalog, depts)
    seed_clinical_extras(patients)
    seed_appointments(patients, depts)
    seed_notifications(staff)
    print("done:", json.dumps(STATS, indent=1))
    print(f"staff sign-in: <given>.<family> / {STAFF_PASSWORD} (e.g. joseph.mbugua — administrator, amina.hassan — clinician)")


if __name__ == "__main__":
    main()
