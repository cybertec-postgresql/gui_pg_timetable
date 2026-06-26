import { createContext, useContext, useState, type ReactNode } from "react";

export type Lang = "en" | "es" | "de" | "hi" | "uk";

export const LANGS: { code: Lang; label: string }[] = [
  { code: "en", label: "English" },
  { code: "es", label: "Español" },
  { code: "de", label: "Deutsch" },
  { code: "hi", label: "हिन्दी" },
  { code: "uk", label: "Українська" },
];

// Translation dictionary. English is the source/fallback; every key exists in
// all languages.
const dict: Record<Lang, Record<string, string>> = {
  en: {
    dashboard: "Dashboard", chains: "Chains", runs: "Runs", live: "Live", schedule: "Schedule",
    search: "Search", installations: "Installations", users: "Users", alerts: "Alerts",
    login: "Log in", logout: "Log out", email: "Email", password: "Password", language: "Language",
    liveChains: "Live chains", paused: "Paused", onDemand: "On-demand", runs24h: "Runs (24h)",
    failures24h: "Failures (24h)", workers: "Workers online",
    executions24h: "Executions · 24h", tasksByKind: "Tasks by kind", topFailing: "Top failing chains · 7d",
    noFailures: "No failures in range.", noData: "No data in range.",
    ok: "OK", failed: "Failed", running: "Running", successRate: "Success rate (24h)",
    allHealthy: "All chains healthy — no failures in range.", total: "Total",
    chain: "Chain", step: "Step", duration: "Duration",
    tasks: "Tasks", lastRun: "Last run", state: "State", worker: "Worker", newChain: "New chain",
    import: "Import", never: "never",
    name: "Name", test: "Test", remove: "Remove", back: "Back",
    addInstallation: "Add installation", noInstallations: "No installations registered yet.",
    save: "Save", cancel: "Cancel", create: "Create", del: "Delete", edit: "Edit", clone: "Clone",
    diagnose: "Diagnose", run: "Run", runNow: "Run now", pause: "Pause", resume: "Resume", stop: "Stop",
    exportJson: "Export JSON", exportSql: "Export SQL", close: "Close",
    loading: "Loading…", searching: "Searching…", noResults: "No results.", any: "any", pipeline: "Pipeline",
    executions: "Executions", workerLogs: "Worker logs", guiAudit: "GUI audit", textLabel: "Text",
    range: "Range", status: "Status", level: "Level", saveSearch: "Save search", exportCsv: "Export CSV",
    allInstallations: "All installations", savedLabel: "Saved:", command: "Command", message: "Message",
    time: "Time", action: "Action", target: "Target", summaryLabel: "Summary", kind: "Kind", user: "User",
    upcomingRuns: "Upcoming runs", notTimeScheduled: "Not time-scheduled",
    addUser: "Add user", displayName: "Display name", role: "Role", active: "active", disabledState: "disabled",
    disable: "Disable", enable: "Enable", signOut: "Sign out", access: "Access",
    connectionDsn: "Connection DSN", production: "Production", schemaLabel: "Schema",
    explain: "Explain", aiExplanation: "AI explanation", dismiss: "Dismiss", analyzingFailure: "Analyzing the failure…",
    viewFull: "View full", copy: "Copy", copied: "Copied",
  },
  es: {
    dashboard: "Panel", chains: "Cadenas", runs: "Ejecuciones", live: "En vivo", schedule: "Programación",
    search: "Buscar", installations: "Instalaciones", users: "Usuarios", alerts: "Alertas",
    login: "Iniciar sesión", logout: "Cerrar sesión", email: "Correo", password: "Contraseña", language: "Idioma",
    liveChains: "Cadenas activas", paused: "Pausadas", onDemand: "Bajo demanda", runs24h: "Ejecuciones (24 h)",
    failures24h: "Fallos (24 h)", workers: "Workers en línea",
    executions24h: "Ejecuciones · 24 h", tasksByKind: "Tareas por tipo", topFailing: "Cadenas con más fallos · 7 d",
    noFailures: "Sin fallos en el periodo.", noData: "Sin datos en el periodo.",
    ok: "OK", failed: "Fallidas", running: "En curso", successRate: "Tasa de éxito (24 h)",
    allHealthy: "Todas las cadenas sanas — sin fallos en el periodo.", total: "Total",
    chain: "Cadena", step: "Paso", duration: "Duración",
    tasks: "Tareas", lastRun: "Última ejecución", state: "Estado", worker: "Worker", newChain: "Nueva cadena",
    import: "Importar", never: "nunca",
    name: "Nombre", test: "Probar", remove: "Eliminar", back: "Atrás",
    addInstallation: "Agregar instalación", noInstallations: "Aún no hay instalaciones registradas.",
    save: "Guardar", cancel: "Cancelar", create: "Crear", del: "Eliminar", edit: "Editar", clone: "Clonar",
    diagnose: "Diagnosticar", run: "Ejecutar", runNow: "Ejecutar ahora", pause: "Pausar", resume: "Reanudar", stop: "Detener",
    exportJson: "Exportar JSON", exportSql: "Exportar SQL", close: "Cerrar",
    loading: "Cargando…", searching: "Buscando…", noResults: "Sin resultados.", any: "cualquiera", pipeline: "Flujo",
    executions: "Ejecuciones", workerLogs: "Registros de worker", guiAudit: "Auditoría GUI", textLabel: "Texto",
    range: "Rango", status: "Estado", level: "Nivel", saveSearch: "Guardar búsqueda", exportCsv: "Exportar CSV",
    allInstallations: "Todas las instalaciones", savedLabel: "Guardadas:", command: "Comando", message: "Mensaje",
    time: "Hora", action: "Acción", target: "Objetivo", summaryLabel: "Resumen", kind: "Tipo", user: "Usuario",
    upcomingRuns: "Próximas ejecuciones", notTimeScheduled: "Sin programación horaria",
    addUser: "Agregar usuario", displayName: "Nombre visible", role: "Rol", active: "activo", disabledState: "desactivado",
    disable: "Desactivar", enable: "Activar", signOut: "Cerrar sesión", access: "Acceso",
    connectionDsn: "DSN de conexión", production: "Producción", schemaLabel: "Esquema",
    explain: "Explicar", aiExplanation: "Explicación IA", dismiss: "Descartar", analyzingFailure: "Analizando el fallo…",
    viewFull: "Ver completo", copy: "Copiar", copied: "Copiado",
  },
  de: {
    dashboard: "Übersicht", chains: "Ketten", runs: "Läufe", live: "Live", schedule: "Zeitplan",
    search: "Suche", installations: "Installationen", users: "Benutzer", alerts: "Warnungen",
    login: "Anmelden", logout: "Abmelden", email: "E-Mail", password: "Passwort", language: "Sprache",
    liveChains: "Aktive Ketten", paused: "Pausiert", onDemand: "Auf Abruf", runs24h: "Läufe (24 h)",
    failures24h: "Fehler (24 h)", workers: "Worker online",
    executions24h: "Ausführungen · 24 h", tasksByKind: "Schritte nach Typ", topFailing: "Häufigste Fehlerketten · 7 T",
    noFailures: "Keine Fehler im Zeitraum.", noData: "Keine Daten im Zeitraum.",
    ok: "OK", failed: "Fehler", running: "Läuft", successRate: "Erfolgsrate (24 h)",
    allHealthy: "Alle Ketten gesund — keine Fehler im Zeitraum.", total: "Gesamt",
    chain: "Kette", step: "Schritt", duration: "Dauer",
    tasks: "Schritte", lastRun: "Letzter Lauf", state: "Status", worker: "Worker", newChain: "Neue Kette",
    import: "Importieren", never: "nie",
    name: "Name", test: "Testen", remove: "Entfernen", back: "Zurück",
    addInstallation: "Installation hinzufügen", noInstallations: "Noch keine Installationen registriert.",
    save: "Speichern", cancel: "Abbrechen", create: "Erstellen", del: "Löschen", edit: "Bearbeiten", clone: "Klonen",
    diagnose: "Diagnose", run: "Ausführen", runNow: "Jetzt ausführen", pause: "Pausieren", resume: "Fortsetzen", stop: "Stoppen",
    exportJson: "JSON exportieren", exportSql: "SQL exportieren", close: "Schließen",
    loading: "Laden…", searching: "Suche…", noResults: "Keine Ergebnisse.", any: "beliebig", pipeline: "Pipeline",
    executions: "Ausführungen", workerLogs: "Worker-Logs", guiAudit: "GUI-Audit", textLabel: "Text",
    range: "Zeitraum", status: "Status", level: "Level", saveSearch: "Suche speichern", exportCsv: "CSV exportieren",
    allInstallations: "Alle Installationen", savedLabel: "Gespeichert:", command: "Befehl", message: "Nachricht",
    time: "Zeit", action: "Aktion", target: "Ziel", summaryLabel: "Zusammenfassung", kind: "Typ", user: "Benutzer",
    upcomingRuns: "Anstehende Läufe", notTimeScheduled: "Nicht zeitgeplant",
    addUser: "Benutzer hinzufügen", displayName: "Anzeigename", role: "Rolle", active: "aktiv", disabledState: "deaktiviert",
    disable: "Deaktivieren", enable: "Aktivieren", signOut: "Abmelden", access: "Zugriff",
    connectionDsn: "Verbindungs-DSN", production: "Produktion", schemaLabel: "Schema",
    explain: "Erklären", aiExplanation: "KI-Erklärung", dismiss: "Verwerfen", analyzingFailure: "Fehler wird analysiert…",
    viewFull: "Vollständig anzeigen", copy: "Kopieren", copied: "Kopiert",
  },
  hi: {
    dashboard: "डैशबोर्ड", chains: "चेन", runs: "रन", live: "लाइव", schedule: "शेड्यूल",
    search: "खोज", installations: "इंस्टॉलेशन", users: "उपयोगकर्ता", alerts: "अलर्ट",
    login: "लॉग इन", logout: "लॉग आउट", email: "ईमेल", password: "पासवर्ड", language: "भाषा",
    liveChains: "सक्रिय चेन", paused: "रुकी हुई", onDemand: "मांग पर", runs24h: "रन (24घं)",
    failures24h: "विफलताएँ (24घं)", workers: "ऑनलाइन वर्कर",
    executions24h: "निष्पादन · 24घं", tasksByKind: "प्रकार अनुसार टास्क", topFailing: "सर्वाधिक विफल चेन · 7दि",
    noFailures: "इस अवधि में कोई विफलता नहीं।", noData: "इस अवधि में कोई डेटा नहीं।",
    ok: "ठीक", failed: "विफल", running: "चालू", successRate: "सफलता दर (24घं)",
    allHealthy: "सभी चेन स्वस्थ — कोई विफलता नहीं।", total: "कुल",
    chain: "चेन", step: "चरण", duration: "अवधि",
    tasks: "टास्क", lastRun: "अंतिम रन", state: "स्थिति", worker: "वर्कर", newChain: "नई चेन",
    import: "आयात", never: "कभी नहीं",
    name: "नाम", test: "जाँचें", remove: "हटाएँ", back: "वापस",
    addInstallation: "इंस्टॉलेशन जोड़ें", noInstallations: "अभी तक कोई इंस्टॉलेशन पंजीकृत नहीं है।",
    save: "सहेजें", cancel: "रद्द करें", create: "बनाएँ", del: "हटाएँ", edit: "संपादित करें", clone: "क्लोन",
    diagnose: "निदान", run: "चलाएँ", runNow: "अभी चलाएँ", pause: "ठहराएँ", resume: "पुनः आरंभ", stop: "रोकें",
    exportJson: "JSON निर्यात", exportSql: "SQL निर्यात", close: "बंद करें",
    loading: "लोड हो रहा है…", searching: "खोज रहे हैं…", noResults: "कोई परिणाम नहीं।", any: "कोई भी", pipeline: "पाइपलाइन",
    executions: "निष्पादन", workerLogs: "वर्कर लॉग", guiAudit: "GUI ऑडिट", textLabel: "टेक्स्ट",
    range: "अवधि", status: "स्थिति", level: "स्तर", saveSearch: "खोज सहेजें", exportCsv: "CSV निर्यात",
    allInstallations: "सभी इंस्टॉलेशन", savedLabel: "सहेजी गई:", command: "कमांड", message: "संदेश",
    time: "समय", action: "क्रिया", target: "लक्ष्य", summaryLabel: "सारांश", kind: "प्रकार", user: "उपयोगकर्ता",
    upcomingRuns: "आगामी रन", notTimeScheduled: "समय-निर्धारित नहीं",
    addUser: "उपयोगकर्ता जोड़ें", displayName: "प्रदर्शित नाम", role: "भूमिका", active: "सक्रिय", disabledState: "निष्क्रिय",
    disable: "निष्क्रिय करें", enable: "सक्रिय करें", signOut: "साइन आउट", access: "पहुँच",
    connectionDsn: "कनेक्शन DSN", production: "प्रोडक्शन", schemaLabel: "स्कीमा",
    explain: "समझाएँ", aiExplanation: "AI व्याख्या", dismiss: "खारिज करें", analyzingFailure: "विफलता का विश्लेषण…",
    viewFull: "पूरा देखें", copy: "कॉपी करें", copied: "कॉपी किया गया",
  },
  uk: {
    dashboard: "Панель", chains: "Ланцюги", runs: "Запуски", live: "Наживо", schedule: "Розклад",
    search: "Пошук", installations: "Інсталяції", users: "Користувачі", alerts: "Сповіщення",
    login: "Увійти", logout: "Вийти", email: "Ел. пошта", password: "Пароль", language: "Мова",
    liveChains: "Активні ланцюги", paused: "Призупинено", onDemand: "За запитом", runs24h: "Запуски (24 год)",
    failures24h: "Збої (24 год)", workers: "Воркери онлайн",
    executions24h: "Виконання · 24 год", tasksByKind: "Завдання за типом", topFailing: "Найбільш збійні ланцюги · 7 дн",
    noFailures: "Немає збоїв за період.", noData: "Немає даних за період.",
    ok: "OK", failed: "Збій", running: "Виконується", successRate: "Успішність (24 год)",
    allHealthy: "Усі ланцюги справні — збоїв за період немає.", total: "Усього",
    chain: "Ланцюг", step: "Крок", duration: "Тривалість",
    tasks: "Завдання", lastRun: "Останній запуск", state: "Стан", worker: "Воркер", newChain: "Новий ланцюг",
    import: "Імпорт", never: "ніколи",
    name: "Назва", test: "Перевірити", remove: "Видалити", back: "Назад",
    addInstallation: "Додати інсталяцію", noInstallations: "Інсталяції ще не зареєстровані.",
    save: "Зберегти", cancel: "Скасувати", create: "Створити", del: "Видалити", edit: "Редагувати", clone: "Клонувати",
    diagnose: "Діагностика", run: "Запустити", runNow: "Запустити зараз", pause: "Призупинити", resume: "Відновити", stop: "Зупинити",
    exportJson: "Експорт JSON", exportSql: "Експорт SQL", close: "Закрити",
    loading: "Завантаження…", searching: "Пошук…", noResults: "Немає результатів.", any: "будь-який", pipeline: "Конвеєр",
    executions: "Виконання", workerLogs: "Логи воркера", guiAudit: "Аудит GUI", textLabel: "Текст",
    range: "Період", status: "Статус", level: "Рівень", saveSearch: "Зберегти пошук", exportCsv: "Експорт CSV",
    allInstallations: "Усі інсталяції", savedLabel: "Збережені:", command: "Команда", message: "Повідомлення",
    time: "Час", action: "Дія", target: "Ціль", summaryLabel: "Підсумок", kind: "Тип", user: "Користувач",
    upcomingRuns: "Найближчі запуски", notTimeScheduled: "Без розкладу за часом",
    addUser: "Додати користувача", displayName: "Відображуване ім'я", role: "Роль", active: "активний", disabledState: "вимкнено",
    disable: "Вимкнути", enable: "Увімкнути", signOut: "Вийти", access: "Доступ",
    connectionDsn: "DSN підключення", production: "Продакшн", schemaLabel: "Схема",
    explain: "Пояснити", aiExplanation: "Пояснення ШІ", dismiss: "Відхилити", analyzingFailure: "Аналіз збою…",
    viewFull: "Переглянути повністю", copy: "Копіювати", copied: "Скопійовано",
  },
};

function initialLang(): Lang {
  const s = typeof localStorage !== "undefined" ? localStorage.getItem("pgtt-lang") : null;
  return s === "es" || s === "de" || s === "hi" || s === "uk" || s === "en" ? s : "en";
}

interface I18n {
  lang: Lang;
  setLang: (l: Lang) => void;
  t: (key: string) => string;
}

const Ctx = createContext<I18n>({ lang: "en", setLang: () => {}, t: (k) => k });

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>(initialLang());
  const setLang = (l: Lang) => {
    setLangState(l);
    try {
      localStorage.setItem("pgtt-lang", l);
    } catch {
      /* ignore */
    }
  };
  // fall back to English, then the raw key, so a missing translation never blanks.
  const t = (key: string) => dict[lang][key] ?? dict.en[key] ?? key;
  return <Ctx.Provider value={{ lang, setLang, t }}>{children}</Ctx.Provider>;
}

export const useI18n = () => useContext(Ctx);
