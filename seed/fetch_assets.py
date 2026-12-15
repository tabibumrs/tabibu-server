"""Downloads the demo seeder's images once, into seed/assets/, and records
where each came from in seed/assets/SOURCES.md.

- Drugs, equipment, consumables, imaging: Wikimedia Commons, openly
  licensed files only (CC0 / public domain / CC BY / CC BY-SA), first
  matching bitmap per search, 800px thumbnail.
- Staff and patient portraits: randomuser.me's demo portraits (published
  for placeholder/demo data).

Re-running skips files already present, so seeding stays offline after
the first fetch.

    uv run --with requests python seed/fetch_assets.py
"""
import json
import pathlib
import re
import time

import requests

ROOT = pathlib.Path(__file__).parent / "assets"
UA = {"User-Agent": "TabibuDemoSeeder/1.0 (demo data for a hospital system; contact support@tabibu.health)"}
BAD_TITLE = re.compile(
    r"3d|ball|stick|molecule|structure|formula|skeletal|spacefill|pathway|diagram|"
    r"synthesis|chart|map|logo|poster|advert|engraving|etching|illustration|drawing|"
    r"1[89]\d\d|museum|patient|gonorr|penis|genital|wound",
    re.I,
)
OK_LICENSES = re.compile(r"^(cc0|public domain|pd|cc by(-sa)?( \d\.\d)?)", re.I)

# key -> Commons search terms (tried in order until one yields a licensed bitmap)
COMMONS = {
    # drugs (keys match seed_demo.py's DRUG_IMAGES)
    "acetaminophen": ["paracetamol tablets blister", "paracetamol tablets"],
    "ibuprofen": ["ibuprofen tablets", "ibuprofen"],
    "amoxicillin": ["amoxicillin capsules", "amoxicillin"],
    "doxycycline": ["doxycycline capsules", "doxycycline"],
    "metronidazole": ["metronidazole tablets", "metronidazole"],
    "ceftriaxone": ["ceftriaxone vial", "ceftriaxone injection"],
    "cefixime": ["cefixime tablets blister", "antibiotic tablets blister pack"],
    "penicillin": ["penicillin injection vial", "antibiotic vial"],
    "chloroquine": ["chloroquine tablets", "chloroquine"],
    "albendazole": ["albendazole tablet", "deworming tablets"],
    "ivermectin": ["ivermectin tablets", "ivermectin"],
    "cetirizine": ["cetirizine tablets", "cetirizine"],
    "efavirenz": ["antiretroviral tablets", "HIV pills"],
    "lamivudine": ["antiretroviral pill bottle", "pill bottle tablets"],
    "tenofovir": ["truvada pills", "blue tablets"],
    "nevirapine": ["nevirapine tablets", "white round tablets"],
    "lopinavir": ["kaletra tablets", "red tablets"],
    "arv-bottle": ["antiretroviral drugs bottle", "HIV medication bottles"],
    "cotrimoxazole": ["co-trimoxazole tablets", "bactrim tablets"],
    "medroxyprogesterone": ["depo provera injection", "contraceptive injection vial"],
    "vaccine-vial": ["vaccine vial", "vaccine vials"],
    "streptomycin": ["injection vial powder", "glass vial medicine"],
    # equipment & consumables
    "wheelchair": ["wheelchair empty", "standard wheelchair"],
    "wheelchair-2": ["wheelchair hospital corridor", "transport wheelchair"],
    "crutches": ["crutch walking aid aluminium", "forearm crutch"],
    "walking-frame": ["walking frame aluminium", "rollator"],
    "stethoscope": ["stethoscope"],
    "bp-monitor": ["sphygmomanometer", "blood pressure monitor"],
    "bp-monitor-2": ["digital blood pressure monitor"],
    "thermometer": ["digital thermometer", "clinical thermometer"],
    "pulse-oximeter": ["pulse oximeter"],
    "glucometer": ["glucose meter", "glucometer"],
    "syringe": ["disposable syringe", "syringe"],
    "syringes-box": ["box of syringes", "syringes packaged"],
    "gloves": ["examination gloves", "nitrile gloves"],
    "gloves-2": ["latex gloves"],
    "iv-set": ["intravenous drip", "infusion set"],
    "iv-bag": ["normal saline infusion bottle", "iv fluid bag hanging"],
    "cannula": ["intravenous cannula", "peripheral venous catheter"],
    "face-mask": ["surgical mask", "medical face mask"],
    "gauze": ["gauze swabs", "sterile gauze pads"],
    "bandage": ["elastic bandage", "crepe bandage"],
    "hospital-bed": ["hospital bed"],
    "stretcher": ["ambulance cot", "emergency stretcher"],
    "oxygen-cylinder": ["oxygen cylinders", "oxygen tank cylinder"],
    "oxygen-concentrator": ["oxygen concentrator"],
    "nebulizer": ["nebulizer machine", "nebuliser mask"],
    "suction-machine": ["portable suction unit", "aspirator medical device"],
    "infusion-pump": ["infusion pump"],
    "defibrillator": ["defibrillator", "automated external defibrillator"],
    "ecg-machine": ["electrocardiograph", "ECG machine"],
    "patient-monitor": ["patient monitor", "vital signs monitor"],
    "microscope": ["binocular microscope laboratory", "light microscope"],
    "centrifuge": ["laboratory centrifuge", "centrifuge"],
    "test-tubes": ["blood collection tubes", "vacutainer"],
    "rdt": ["malaria rapid diagnostic test", "rapid diagnostic test"],
    "urine-strips": ["urine test strip", "urinalysis dipstick"],
    "autoclave": ["laboratory autoclave", "steam sterilizer hospital"],
    "ultrasound": ["ultrasound machine"],
    "xray-machine": ["digital radiography room", "x-ray room hospital"],
    "mri": ["MRI scanner", "magnetic resonance imaging scanner"],
    "ct": ["CT scanner", "computed tomography scanner"],
    "dental-chair": ["dental chair", "dentist chair"],
    "baby-scale": ["infant scale", "baby weighing scale"],
    "weighing-scale": ["bathroom scale digital", "body weight scale"],
    "first-aid": ["first aid kit"],
    # orderables
    "xray-chest": ["chest radiograph", "chest x-ray"],
    "ct-head": ["CT scan head", "computed tomography of the head"],
    "eeg": ["electroencephalography", "EEG recording"],
    "blood-draw": ["venipuncture", "blood test tube arm"],
    "lab-bench": ["clinical laboratory", "medical laboratory"],
    "malaria-smear": ["plasmodium falciparum blood smear", "malaria blood film"],
    "vaccination": ["child receiving vaccine", "vaccine injection arm"],
    "sputum": ["sputum sample", "sputum container"],
    "logo": ["hospital Nairobi", "Kenyatta National Hospital"],
}


def commons_search(term: str):
    r = requests.get(
        "https://commons.wikimedia.org/w/api.php",
        params={
            "action": "query",
            "format": "json",
            "generator": "search",
            "gsrsearch": f"{term} filetype:bitmap",
            "gsrnamespace": 6,
            "gsrlimit": 12,
            "prop": "imageinfo",
            "iiprop": "url|mime|extmetadata",
            "iiurlwidth": 800,
        },
        headers=UA,
        timeout=30,
    )
    r.raise_for_status()
    pages = (r.json().get("query") or {}).get("pages") or {}
    for page in sorted(pages.values(), key=lambda p: p.get("index", 99)):
        info = (page.get("imageinfo") or [{}])[0]
        if info.get("mime") != "image/jpeg":
            continue
        if BAD_TITLE.search(page.get("title", "")):
            continue
        meta = info.get("extmetadata") or {}
        lic = (meta.get("LicenseShortName") or {}).get("value", "")
        if not OK_LICENSES.match(lic.strip()):
            continue
        artist = re.sub("<[^>]+>", "", (meta.get("Artist") or {}).get("value", "")).strip()
        return {
            "url": info.get("thumburl") or info["url"],
            "page": info.get("descriptionurl"),
            "license": lic,
            "artist": artist or "Unknown",
            "title": page.get("title"),
        }
    return None


def main():
    ROOT.mkdir(parents=True, exist_ok=True)
    manifest_path = ROOT / "manifest.json"
    manifest = json.loads(manifest_path.read_text()) if manifest_path.exists() else {}

    for key, terms in COMMONS.items():
        target = ROOT / f"{key}.jpg"
        if target.exists() and key in manifest:
            continue
        hit = None
        for term in terms:
            try:
                hit = commons_search(term)
            except Exception as e:  # noqa: BLE001
                print("search failed", key, term, e)
            if hit:
                break
            time.sleep(0.5)
        if not hit:
            print("no licensed image for", key)
            continue
        try:
            img = requests.get(hit["url"], headers=UA, timeout=60)
            img.raise_for_status()
            target.write_bytes(img.content)
            manifest[key] = hit
            print("ok", key, hit["license"])
        except Exception as e:  # noqa: BLE001
            print("download failed", key, e)
        time.sleep(0.4)

    # Portraits — randomuser.me demo photos.
    for sex in ("men", "women"):
        for i in range(60):
            key = f"portrait-{sex}-{i}"
            target = ROOT / f"{key}.jpg"
            if target.exists():
                continue
            url = f"https://randomuser.me/api/portraits/{sex}/{i}.jpg"
            try:
                img = requests.get(url, headers=UA, timeout=30)
                img.raise_for_status()
                target.write_bytes(img.content)
                manifest[key] = {"url": url, "page": "https://randomuser.me", "license": "randomuser.me demo portrait", "artist": "randomuser.me"}
            except Exception as e:  # noqa: BLE001
                print("portrait failed", key, e)

    manifest_path.write_text(json.dumps(manifest, indent=2))
    lines = [
        "# Demo seed image sources",
        "",
        "Every image under seed/assets/ — where it came from and its license.",
        "Commons files are used under their stated license; randomuser.me portraits",
        "are its published demo photos.",
        "",
        "| File | License | Author | Source |",
        "|---|---|---|---|",
    ]
    for key in sorted(manifest):
        m = manifest[key]
        lines.append(f"| {key}.jpg | {m['license']} | {m['artist'][:60].replace('|', '/')} | {m.get('page') or m['url']} |")
    (ROOT / "SOURCES.md").write_text("\n".join(lines) + "\n")
    print("done:", len(manifest), "files")


if __name__ == "__main__":
    main()
