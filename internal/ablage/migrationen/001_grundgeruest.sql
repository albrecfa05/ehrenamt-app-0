-- Regeln: jede Vereinstabelle hat org_id, IDs sind UUIDs, Zeiten stehen in UTC.
-- Verweise laufen über (org_id, id): Ein Datensatz kann nie auf einen anderen Verein zeigen.

CREATE TABLE organisation (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  erstellt TEXT NOT NULL
);

CREATE TABLE konto (
  id TEXT PRIMARY KEY,
  anmeldename TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  passwort_hash TEXT NOT NULL,
  aktiv BOOLEAN NOT NULL DEFAULT TRUE,
  erstellt TEXT NOT NULL
);

-- Rechte gelten je Verein; niemand sieht automatisch alles.
CREATE TABLE konto_rolle (
  konto_id TEXT NOT NULL REFERENCES konto(id) ON DELETE CASCADE,
  org_id TEXT NOT NULL REFERENCES organisation(id),
  rolle TEXT NOT NULL CHECK (rolle IN ('verwaltung', 'mitarbeit')),
  PRIMARY KEY (konto_id, org_id)
);

CREATE TABLE sitzung (
  token_hash TEXT PRIMARY KEY,
  konto_id TEXT NOT NULL REFERENCES konto(id) ON DELETE CASCADE,
  ablauf TEXT NOT NULL
);

-- Von Personen nur der Name; keine Kontaktdaten, kein Geburtsdatum, keine Bankdaten.
CREATE TABLE person (
  id TEXT PRIMARY KEY,
  org_id TEXT NOT NULL REFERENCES organisation(id),
  vorname TEXT NOT NULL,
  nachname TEXT NOT NULL,
  minderjaehrig BOOLEAN NOT NULL DEFAULT FALSE,
  erstellt TEXT NOT NULL,
  UNIQUE (org_id, id)
);

CREATE TABLE gruppe (
  id TEXT PRIMARY KEY,
  org_id TEXT NOT NULL REFERENCES organisation(id),
  name TEXT NOT NULL,
  art TEXT NOT NULL CHECK (art IN ('mannschaft', 'training', 'helferkreis', 'gremium', 'projekt')),
  erstellt TEXT NOT NULL,
  UNIQUE (org_id, id)
);

-- Zugehörigkeit mit von/bis statt Überschreiben.
CREATE TABLE gruppenzugehoerigkeit (
  id TEXT PRIMARY KEY,
  org_id TEXT NOT NULL,
  gruppe_id TEXT NOT NULL,
  person_id TEXT NOT NULL,
  funktion TEXT NOT NULL DEFAULT '',
  von TEXT NOT NULL,
  bis TEXT,
  FOREIGN KEY (org_id, gruppe_id) REFERENCES gruppe(org_id, id),
  FOREIGN KEY (org_id, person_id) REFERENCES person(org_id, id)
);
CREATE UNIQUE INDEX zugehoerigkeit_aktuell ON gruppenzugehoerigkeit (gruppe_id, person_id) WHERE bis IS NULL;

CREATE TABLE termin (
  id TEXT PRIMARY KEY,
  org_id TEXT NOT NULL REFERENCES organisation(id),
  titel TEXT NOT NULL,
  art TEXT NOT NULL CHECK (art IN ('spiel', 'training', 'veranstaltung', 'sitzung', 'sonstiges')),
  beginn TEXT NOT NULL,
  ende TEXT,
  ort TEXT NOT NULL DEFAULT '',
  notiz TEXT NOT NULL DEFAULT '',
  gruppe_id TEXT,
  erstellt TEXT NOT NULL,
  UNIQUE (org_id, id),
  FOREIGN KEY (org_id, gruppe_id) REFERENCES gruppe(org_id, id)
);
CREATE INDEX termin_beginn ON termin (org_id, beginn);

CREATE TABLE aufgabe (
  id TEXT PRIMARY KEY,
  org_id TEXT NOT NULL REFERENCES organisation(id),
  titel TEXT NOT NULL,
  beschreibung TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('offen', 'in_arbeit', 'wartet', 'erledigt')),
  wartet_auf TEXT NOT NULL DEFAULT '',
  frist TEXT,
  person_id TEXT,
  termin_id TEXT,
  erledigt_am TEXT,
  erstellt TEXT NOT NULL,
  UNIQUE (org_id, id),
  FOREIGN KEY (org_id, person_id) REFERENCES person(org_id, id),
  FOREIGN KEY (org_id, termin_id) REFERENCES termin(org_id, id)
);
CREATE INDEX aufgabe_status ON aufgabe (org_id, status, frist);

-- Protokoll: nur anfügen. Bei Personen steht nie der Name im Text, nur der Verweis.
CREATE TABLE ereignis (
  nr INTEGER PRIMARY KEY AUTOINCREMENT,
  org_id TEXT NOT NULL REFERENCES organisation(id),
  zeitpunkt TEXT NOT NULL,
  konto_id TEXT,
  art TEXT NOT NULL,
  objekt TEXT NOT NULL,
  objekt_id TEXT NOT NULL,
  text TEXT NOT NULL
);
CREATE INDEX ereignis_org ON ereignis (org_id, nr);
CREATE TRIGGER ereignis_nicht_aendern BEFORE UPDATE ON ereignis BEGIN SELECT RAISE(ABORT, 'Protokoll ist unveränderlich'); END;
CREATE TRIGGER ereignis_nicht_loeschen BEFORE DELETE ON ereignis BEGIN SELECT RAISE(ABORT, 'Protokoll ist unveränderlich'); END;
