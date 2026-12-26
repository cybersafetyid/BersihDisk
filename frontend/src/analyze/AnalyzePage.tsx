// AnalyzePage.tsx — the "scan drive" view: pick a drive, see what takes up the
// most space as a DaisyDisk-style chart, drill into folders, and hand the biggest
// items to the same guarded delete flow the cleaner uses. Sensitive locations
// keep their risk badge and a blocked one can never be selected.
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "../common/Icon";
import { RiskBadge } from "../common/RiskBadge";
import { DriveSelector } from "../drives/DriveSelector";
import { Sunburst, paletteColor, type Ring } from "./Sunburst";
import { pruneRings } from "./prune";
import type { RiskEntry } from "../results/ConfirmModal";
import { formatSize, formatNumber, formatPercent, shortPath } from "../lib/format";
import { coveredByAncestor, hasSelectedBelow, isInside } from "../lib/paths";
import * as api from "../backend";
import { useI18n } from "../i18n/i18n";
import type { AnalyzeEntry, AnalyzeProgress, DriveUI, Level } from "../lib/types";

/** What the UI remembers about every entry it has seen, for selection maths. */
interface Known {
  size: number;
  level: Level;
  reasons?: string[];
}

interface Props {
  drives: DriveUI[];
  /** False while another tab is shown: the page stays mounted to keep its results. */
  active: boolean;
  /** Bumped after a delete so the current folder is re-measured. */
  refreshKey: number;
  /** Paths the last delete removed. */
  removed: string[];
  onNotify: (message: string, detail?: string, variant?: "success" | "error" | "info") => void;
  onReveal: (path: string) => void;
  onDelete: (paths: string[], sizes: number[], risks: RiskEntry[], totalBytes: number) => void;
}

const LIST_CAP = 150;
const baseName = (p: string) => p.split(/[\\/]/).filter(Boolean).pop() ?? p;

export function AnalyzePage({ drives, active, refreshKey, removed, onNotify, onReveal, onDelete }: Props) {
  const { t, p } = useI18n();

  const [drive, setDrive] = useState<string | null>(null);
  const [rings, setRings] = useState<Ring[]>([]);
  const [analyzing, setAnalyzing] = useState(false);
  const [progress, setProgress] = useState<AnalyzeProgress | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [known, setKnown] = useState<Map<string, Known>>(new Map());
  const [hovered, setHovered] = useState<AnalyzeEntry | null>(null);
  const [showAll, setShowAll] = useState(false);

  // The path a finished listing is expected to belong to, and how many rings to
  // keep. A stale result (from a listing we replaced) is ignored.
  const pending = useRef<{ path: string; truncateTo: number } | null>(null);
  const ringsRef = useRef<Ring[]>([]);
  ringsRef.current = rings;
  const refreshSeen = useRef(refreshKey);

  // navigate starts a listing of `path`, keeping the first `truncateTo` rings.
  const navigate = useCallback((path: string, truncateTo: number) => {
    pending.current = { path, truncateTo };
    setRings((rs) => rs.slice(0, truncateTo));
    setError(null);
    setAnalyzing(true);
    setProgress({ path, dirs: 0, total: 0, bytes: 0 });
    api.startAnalyze(path).catch((e) => {
      setAnalyzing(false);
      setError(String(e));
    });
  }, []);

  // Backend events.
  useEffect(() => {
    const offProg = api.onAnalyzeProgress((prog) => setProgress(prog));
    const offDone = api.onAnalyzeFinished((res) => {
      const want = pending.current;
      if (!want || res.path !== want.path) return; // replaced by a newer listing
      pending.current = null;
      setAnalyzing(false);
      setProgress(null);
      if (res.error) {
        setError(res.error);
        onNotify(t("analyze.failed"), res.error, "error");
        return;
      }
      const ring: Ring = { path: res.path, totalBytes: res.totalBytes, entries: res.entries, partial: res.partial, denied: res.denied };
      setRings((rs) => [...rs.slice(0, want.truncateTo), ring]);
      // Remember sizes and risk levels for the selection maths and confirmation.
      setKnown((prev) => {
        const next = new Map(prev);
        for (const e of res.entries) next.set(e.path, { size: e.size, level: e.level, reasons: e.reasons });
        return next;
      });
      setShowAll(false);
    });
    return () => { offProg(); offDone(); };
  }, [onNotify, t]);

  // After a delete, re-measure the folder in view and forget what is gone.
  useEffect(() => {
    if (refreshSeen.current === refreshKey) return;
    refreshSeen.current = refreshKey;
    const rs = pruneRings(ringsRef.current, removed, (x) => known.get(x)?.size ?? 0);
    if (ringsRef.current.length === 0) return;
    setSelected(new Set());
    // The folder in view may itself be gone: show its nearest surviving parent.
    setRings(rs);
    if (rs.length === 0) navigate(ringsRef.current[0].path, 0);
    else navigate(rs[rs.length - 1].path, rs.length - 1);
  }, [refreshKey, removed, known, navigate]);

  const chooseDrive = async (mount: string) => {
    setDrive(mount);
    setSelected(new Set());
    setKnown(new Map());
    setRings([]);
    // A drive chosen (or rescanned) by hand is measured again from scratch.
    await api.clearAnalyzeCache().catch(() => {});
    navigate(mount, 0);
  };

  const current = rings.length > 0 ? rings[rings.length - 1] : null;

  const drill = (entry: AnalyzeEntry, ringIndex: number) => navigate(entry.path, ringIndex + 1);
  const up = () => setRings((rs) => rs.slice(0, -1));
  const toCrumb = (index: number) => setRings((rs) => rs.slice(0, index + 1));

  const toggle = (entry: AnalyzeEntry) => {
    // A blocked location can never be deleted, and a skipped one was never
    // measured (its size is unknown), so neither is selectable.
    if (entry.level === "blocked" || entry.skipped) return;
    // Inside a selected folder: it goes with that folder.
    if (coveredByAncestor(selected, entry.path)) return;
    setSelected((s) => {
      const n = new Set(s);
      n.has(entry.path) ? n.delete(entry.path) : n.add(entry.path);
      return n;
    });
  };
  const selectMany = (paths: string[], on: boolean) =>
    setSelected((s) => {
      const n = new Set(s);
      for (const x of paths) (on ? n.add(x) : n.delete(x));
      return n;
    });

  // Bulk selection ticks regenerable cache only: "safe" just means unprotected,
  // which also covers documents and source code.
  const cachePaths = useMemo(
    () => (current ? current.entries.filter((e) => e.cache && e.level === "safe").map((e) => e.path) : []),
    [current],
  );
  const largePaths = useMemo(
    () => (current ? current.entries.filter((e) => e.cache && e.level === "safe" && e.size >= 100 * 1024 * 1024).map((e) => e.path) : []),
    [current],
  );

  // The locations actually deleted: drop any selected path that sits inside
  // another selected one, because its ancestor removes it too (the deleter
  // dedups the same way). Keeps the promised space, the count, and the delete
  // payload consistent with what will really be removed.
  const deletePaths = useMemo(() => {
    const paths = [...selected];
    return paths.filter((p) => !paths.some((q) => q !== p && isInside(p, q)));
  }, [selected]);

  const selectedBytes = useMemo(() => {
    let total = 0;
    for (const path of deletePaths) total += known.get(path)?.size ?? 0;
    return total;
  }, [deletePaths, known]);

  const risks = useMemo<RiskEntry[]>(() => {
    const out: RiskEntry[] = [];
    for (const path of deletePaths) {
      const k = known.get(path);
      if (!k || (k.level !== "caution" && k.level !== "danger")) continue;
      out.push({ path, level: k.level, reasons: k.reasons });
    }
    return out;
  }, [deletePaths, known]);

  const riskyCount = current ? current.entries.filter((e) => e.level === "caution" || e.level === "danger").length : 0;
  const blockedCount = current ? current.entries.filter((e) => e.level === "blocked").length : 0;

  // At the top of a drive: how far the walk is, and what the listing cannot show.
  const info = drives.find((d) => d.mountPoint === drive);
  const percent = info && progress && progress.path && rings.length === 0 && info.usedBytes > 0
    ? Math.min(99, (progress.bytes / info.usedBytes) * 100)
    : null;
  const unseen = info && current && rings.length === 1 && !current.partial ? info.usedBytes - current.totalBytes : 0;
  const denied = rings.length === 1 ? (current?.denied ?? 0) : 0;

  const requestDelete = () => {
    if (deletePaths.length === 0) return;
    onDelete(deletePaths, deletePaths.map((x) => known.get(x)?.size ?? 0), risks, selectedBytes);
  };

  const cancel = () => {
    api.cancelAnalyze().catch(() => {
      // Only if the binding itself fails do we drop the in-flight listing. On the
      // normal path the backend stops, finishes the listing as partial, and emits
      // it — the finished handler then renders the partial result with its badge.
      pending.current = null;
      setAnalyzing(false);
      setProgress(null);
    });
  };

  const [searchQuery, setSearchQuery] = useState("");
  const [filterType, setFilterType] = useState<"all" | "dirs" | "files">("all");

  // Reset search when folder navigation occurs
  useEffect(() => {
    setSearchQuery("");
  }, [current?.path]);

  const filteredEntries = useMemo(() => {
    if (!current) return [];
    let list = current.entries;
    if (filterType === "dirs") list = list.filter((e) => e.isDir);
    else if (filterType === "files") list = list.filter((e) => !e.isDir);
    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter((e) => e.name.toLowerCase().includes(q));
    }
    return list;
  }, [current, filterType, searchQuery]);

  // A row keeps the colour of its chart segment when the list is filtered.
  const chartIndex = useMemo(() => new Map((current?.entries ?? []).map((e, i) => [e.path, i])), [current]);

  // Overall drives stats for hero overview
  const totalStorageAll = useMemo(() => drives.reduce((acc, d) => acc + d.totalBytes, 0), [drives]);
  const totalUsedAll = useMemo(() => drives.reduce((acc, d) => acc + d.usedBytes, 0), [drives]);
  const totalFreeAll = useMemo(() => drives.reduce((acc, d) => acc + d.freeBytes, 0), [drives]);

  return (
    <section className="analyze fade-in">


      {drives.length === 0 && <div className="empty">{t("drive.none")}</div>}

      {drives.length > 0 && !drive && (
        <div className="analyze-landing">
          <div className="analyze-hero-strip">
            <div className="hero-stat-card">
              <div className="hero-stat-icon">
                <Icon name="harddrive" size={20} />
              </div>
              <div className="hero-stat-data">
                <span className="hero-stat-val">{drives.length}</span>
                <span className="hero-stat-lbl">{t("analyze.totalVolumes")}</span>
              </div>
            </div>
            <div className="hero-stat-card">
              <div className="hero-stat-icon icon-used">
                <Icon name="pie-chart" size={20} />
              </div>
              <div className="hero-stat-data">
                <span className="hero-stat-val">{formatSize(totalUsedAll)}</span>
                <span className="hero-stat-lbl">{t("analyze.totalUsed")}</span>
              </div>
            </div>
            <div className="hero-stat-card">
              <div className="hero-stat-icon icon-free">
                <Icon name="shield-check" size={20} />
              </div>
              <div className="hero-stat-data">
                <span className="hero-stat-val free-val">{formatSize(totalFreeAll)}</span>
                <span className="hero-stat-lbl">{t("analyze.totalFree")}</span>
              </div>
            </div>
            <div className="hero-stat-card">
              <div className="hero-stat-icon">
                <Icon name="monitor" size={20} />
              </div>
              <div className="hero-stat-data">
                <span className="hero-stat-val">{formatSize(totalStorageAll)}</span>
                <span className="hero-stat-lbl">{t("drive.total", { size: "" }).trim() || "Total"}</span>
              </div>
            </div>
          </div>

          <div className="analyze-drive-prompt">
            <div className="prompt-header">
              <h3>{t("analyze.driveOverview")}</h3>
              <p>{t("analyze.driveSubtitle")}</p>
            </div>
            <DriveSelector drives={drives} selected={new Set()} onToggle={chooseDrive} />
          </div>
        </div>
      )}

      {drive && (
        <>
          <nav className="crumbs" aria-label={t("analyze.crumbs")}>
            <span className="crumb-root" aria-hidden="true">
              <Icon name="harddrive" size={15} />
            </span>
            <div className="crumb-track">
              {rings.map((r, i) => {
                const last = i === rings.length - 1;
                const label = i === 0 ? (drives.find((d) => d.mountPoint === r.path)?.name ?? r.path) : baseName(r.path);
                return (
                  <span key={r.path} className="crumb-item">
                    {i > 0 && <Icon name="chevron-right" size={13} className="crumb-sep" />}
                    <button
                      className={`crumb ${last ? "current" : ""}`}
                      onClick={() => !last && toCrumb(i)}
                      aria-current={last ? "page" : undefined}
                      title={r.path}
                    >
                      {label}
                    </button>
                  </span>
                );
              })}
            </div>
            <div className="crumb-right">
              {rings.length > 1 && (
                <button className="btn btn-ghost btn-small crumb-up-btn" onClick={up} title={t("analyze.goUp")}>
                  <Icon name="arrow-left" size={13} />
                  <span>{t("analyze.goUp")}</span>
                </button>
              )}
              <button
                className="btn btn-ghost btn-small"
                onClick={() => chooseDrive(drive)}
                disabled={analyzing}
              >
                <Icon name="refresh" size={13} />
                <span>{t("analyze.rescan")}</span>
              </button>
              <span className="crumb-status">
                {analyzing
                  ? t("analyze.working")
                  : `${formatNumber(current?.entries.length ?? 0)} ${p("plurals.item", current?.entries.length ?? 0)}`}
              </span>
            </div>
          </nav>

          {error && (
            <div className="risk-banner analyze-error">
              <Icon name="triangle-alert" size={16} />
              <span>{t("analyze.failed")}: {error}</span>
            </div>
          )}

          {current && (
            <div className="analyze-body">
              <div className="analyze-chart">
                <Sunburst
                  rings={rings}
                  selected={selected}
                  onDrill={drill}
                  onSelect={toggle}
                  onHover={setHovered}
                  onUp={up}
                />
                <div className={`analyze-hover ${hovered ? "has-hover" : "is-idle"}`}>
                  {hovered ? (
                    <div className="hover-inspector">
                      <div className="hover-top">
                        <span className="hover-icon">
                          <Icon name={hovered.isDir ? "folder" : hovered.isLink ? "copy" : "file"} size={16} />
                        </span>
                        <span className="hover-name" title={hovered.name}>{hovered.name}</span>
                        <span className="hover-size-chip">{formatSize(hovered.size)}</span>
                        <span className="hover-percent-chip">{formatPercent(hovered.size, current.totalBytes)}</span>
                        {hovered.level !== "safe" && <RiskBadge level={hovered.level} reasons={hovered.reasons} />}
                      </div>
                      <div className="hover-path-row" title={hovered.path}>
                        <span className="hover-path">{shortPath(hovered.path, 54)}</span>
                      </div>
                    </div>
                  ) : (
                    <div className="hover-idle">
                      <span>{t("analyze.idleHint")}</span>
                    </div>
                  )}
                </div>
              </div>

              <div className="analyze-panel">
                <div className="results-toolbar">
                  <div className="results-summary">
                    <span className="summary-pill">
                      <Icon name="folder" size={14} />
                      <strong className="accent">{formatSize(current.totalBytes)}</strong>
                      <span className="muted">· {formatNumber(current.entries.length)} {p("plurals.item", current.entries.length)}</span>
                    </span>
                    {current.partial && <span className="badge badge-risk"> {t("analyze.partial")}</span>}
                  </div>

                  <div className="analyze-controls">
                    <div className="analyze-search">
                      <Icon name="search" size={13} className="search-icon" />
                      <input
                        type="text"
                        placeholder={t("analyze.searchPlaceholder")}
                        value={searchQuery}
                        onChange={(e) => setSearchQuery(e.target.value)}
                        className="search-input"
                      />
                      {searchQuery && (
                        <button className="search-clear" onClick={() => setSearchQuery("")} title={t("common.clear")} aria-label={t("common.clear")}>
                          <Icon name="x" size={12} />
                        </button>
                      )}
                    </div>

                    <div className="filter-group">
                      <button
                        className={`filter-btn ${filterType === "all" ? "active" : ""}`}
                        onClick={() => setFilterType("all")}
                      >
                        {t("analyze.filterAll")}
                      </button>
                      <button
                        className={`filter-btn ${filterType === "dirs" ? "active" : ""}`}
                        onClick={() => setFilterType("dirs")}
                      >
                        {t("analyze.filterDirs")}
                      </button>
                      <button
                        className={`filter-btn ${filterType === "files" ? "active" : ""}`}
                        onClick={() => setFilterType("files")}
                      >
                        {t("analyze.filterFiles")}
                      </button>
                    </div>

                    <div className="results-actions">
                      <button
                        className="btn btn-ghost btn-small"
                        onClick={() => selectMany(largePaths, true)}
                        disabled={largePaths.length === 0}
                      >
                        {t("analyze.selectLargeCache")}
                      </button>
                      <button
                        className="btn btn-ghost btn-small"
                        onClick={() => selectMany(cachePaths, true)}
                        disabled={cachePaths.length === 0}
                      >
                        {t("analyze.selectCache")}
                      </button>
                      <button
                        className="btn btn-ghost btn-small"
                        onClick={() => setSelected(new Set())}
                        disabled={selected.size === 0}
                      >
                        {t("results.deselectAll")}
                      </button>
                    </div>
                  </div>
                </div>

                {(riskyCount > 0 || blockedCount > 0) && (
                  <div className="risk-banner">
                    <Icon name="triangle-alert" size={16} />
                    <span>
                      {riskyCount > 0 && t("safety.bannerRisky", { count: riskyCount })}
                      {riskyCount > 0 && blockedCount > 0 && " "}
                      {blockedCount > 0 && t("safety.bannerBlocked", { count: blockedCount })}
                    </span>
                  </div>
                )}

                {(unseen > 1e9 || denied > 0) && (
                  <p className="analyze-note">
                    {unseen > 1e9 && <span>{t("analyze.unseen", { size: formatSize(unseen) })} </span>}
                    {denied > 0 && <span>{t("analyze.denied", { count: formatNumber(denied) })}</span>}
                  </p>
                )}

                <div className="analyze-list">
                  {current.entries.length === 0 && <p className="results-empty">{t("analyze.empty")}</p>}
                  {current.entries.length > 0 && filteredEntries.length === 0 && (
                    <div className="results-empty-filter">
                      <Icon name="search" size={24} />
                      <p>{t("analyze.noResults")}</p>
                    </div>
                  )}

                  {(showAll ? filteredEntries : filteredEntries.slice(0, LIST_CAP)).map((e) => {
                    const i = chartIndex.get(e.path) ?? 0;
                    const covered = coveredByAncestor(selected, e.path);
                    const checked = selected.has(e.path) || covered;
                    const below = !checked && hasSelectedBelow(selected, e.path);
                    const blocked = e.level === "blocked";
                    const isDir = e.isDir && !e.skipped;
                    const percentOfTotal = current.totalBytes > 0 ? (e.size / current.totalBytes) * 100 : 0;

                    return (
                      <div
                        key={e.path}
                        className={`analyze-row ${checked ? "checked" : ""} ${e.level !== "safe" ? `row-${e.level}` : ""}`}
                      >
                        <input
                          type="checkbox"
                          checked={checked}
                          disabled={blocked || e.skipped || covered}
                          ref={(el) => { if (el) el.indeterminate = below; }}
                          onChange={() => toggle(e)}
                          aria-label={t("analyze.select", { name: e.name })}
                        />
                        <span
                          className="analyze-swatch"
                          style={{ background: e.level === "blocked" ? "var(--border)" : paletteColor(i) }}
                        />
                        <div className="analyze-type-badge">
                          <Icon name={isDir ? "folder" : e.isLink ? "copy" : "file"} size={14} />
                        </div>
                        {isDir ? (
                          <button
                            className="analyze-name analyze-drill"
                            onClick={() => drill(e, rings.length - 1)}
                            title={t("analyze.open", { name: e.name })}
                          >
                            <span className="analyze-name-text">{e.name}</span>
                            <Icon name="chevron-right" size={13} className="drill-arrow" />
                          </button>
                        ) : (
                          <span className="analyze-name" title={e.path}>
                            <span className="analyze-name-text">{e.name}</span>
                          </span>
                        )}
                        <RiskBadge level={e.level} reasons={e.reasons} />

                        {/* Relative meter showing proportion in current folder */}
                        <div className="analyze-meter" title={`${formatPercent(e.size, current.totalBytes)}`}>
                          <div
                            className="analyze-meter-fill"
                            style={{
                              width: `${Math.min(100, Math.max(2, percentOfTotal))}%`,
                              background: e.level === "blocked" ? "var(--border)" : paletteColor(i),
                            }}
                          />
                        </div>

                        <span className="analyze-size">{formatSize(e.size)}</span>
                        <span className="analyze-percent">{formatPercent(e.size, current.totalBytes)}</span>
                        <button className="tree-reveal" title={t("tree.reveal")} onClick={() => onReveal(e.path)}>
                          <Icon name="folder-open" size={15} />
                        </button>
                      </div>
                    );
                  })}
                  {!showAll && filteredEntries.length > LIST_CAP && (
                    <button className="btn btn-ghost btn-small analyze-more" onClick={() => setShowAll(true)}>
                      {t("analyze.showMore", { count: formatNumber(filteredEntries.length - LIST_CAP) })}
                    </button>
                  )}
                </div>
              </div>
            </div>
          )}

          {active && <div className="action-bar">
            <button
              className="btn btn-ghost btn-with-icon"
              onClick={() => { cancel(); pending.current = null; setAnalyzing(false); setDrive(null); setRings([]); setSelected(new Set()); }}
            >
              <Icon name="harddrive" size={14} />
              <span>{t("analyze.changeDrive")}</span>
            </button>
            <div className="action-right">
              {deletePaths.length === 0 ? (
                <span className="action-info muted">{t("analyze.selectHint")}</span>
              ) : (
                <span className="action-info">
                  {t("results.selectedCount", { count: deletePaths.length, size: formatSize(selectedBytes) })}
                </span>
              )}
              <button
                className="btn btn-primary btn-large btn-with-icon"
                disabled={deletePaths.length === 0}
                onClick={requestDelete}
              >
                <Icon name="trash" size={16} />
                <span>{t("results.deleteSelected")}</span>
              </button>
            </div>
          </div>}

          {active && analyzing && (
            <div className="modal-backdrop">
              <div className="progress-panel analyze-scanner-modal">
                <div className="progress-head">
                  <div className="progress-phase">
                    <span className="phase-dot on radar-pulse">
                      <Icon name="pie-chart" size={14} />
                    </span>
                    <span className="on">{t("analyze.scanning")}</span>
                  </div>
                  <button className="btn btn-ghost btn-small" onClick={cancel}>{t("scan.cancel")}</button>
                </div>
                <div className="progress-track">
                  {percent === null
                    ? <div className="progress-fill indeterminate" />
                    : <div className="progress-fill" style={{ width: `${percent}%` }} />}
                </div>
                <div className="progress-meta">
                  <span>
                    {t("analyze.reading", { count: formatNumber(progress?.dirs ?? 0) })}
                    {progress && progress.bytes > 0 && ` · ${formatSize(progress.bytes)}`}
                  </span>
                  <span className="muted">{t("analyze.measureNote")}</span>
                </div>
                {progress?.path && <div className="progress-path" title={progress.path}>{shortPath(progress.path, 70)}</div>}
              </div>
            </div>
          )}
        </>
      )}
    </section>
  );
}
