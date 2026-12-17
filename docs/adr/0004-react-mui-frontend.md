# 0004: Frontend mit React, TypeScript, Vite und MUI

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Der Pilot hatte eine handgeschriebene Oberfläche ohne Build-Schritt und eigenes CSS. Für den Neuaufbau wollen wir kein eigenes Designsystem bauen, aber eine konsistente, barrierearme und mobil nutzbare Oberfläche.

## Entscheidung

- **React** mit **TypeScript** (strict), gebaut mit **Vite**.
- **MUI (Material UI)** als Komponentenbibliothek. Anpassungen nur über das Theme (`src/app/theme.ts`).
- **TanStack Query** für Serverzustand (Laden, Cache, Mutationen).
- **Vitest** + **Testing Library** für Komponententests, **ESLint** für Linting.
- **pnpm** als Paketmanager.
- TypeScript ist auf 6.x gepinnt, weil `typescript-eslint` TypeScript 7 noch nicht unterstützt.

## Konsequenzen

- Fertige Komponenten für Formulare, Tabellen, Dialoge, Navigation; Light/Dark-Mode über das Theme.
- Bundle ist größer als handgeschriebenes HTML – für eine interne App unkritisch.
- Routing (z. B. TanStack Router) und ein generierter API-Client werden eingeführt, sobald es mehr als eine Seite bzw. eine Handvoll Endpunkte gibt.

## Verworfene Alternativen

- **Eigenes Designsystem / eigene UI-Adapter-Schicht** – Aufwand ohne Nutzen, solange es nur ein Erscheinungsbild gibt.
- **Tailwind + Headless-Komponenten** – mehr Gestaltungsfreiheit, aber mehr eigene Arbeit an jeder Komponente.
