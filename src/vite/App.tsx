import React, { useEffect, useState, useRef } from "react";
import {
  IconHome,
  IconMusic,
  IconSettings,
  IconKeyboard,
  IconMouse,
  IconVolume,
  IconVolumeOff,
  IconFolderPlus,
  IconFileZip,
  IconFolder,
  IconCheck,
  IconFolderOpen,
  IconSun,
  IconMoon,
  IconArrowsShuffle,
  IconChevronDown,
  IconMinus,
  IconX,
  IconSearch,
  IconTrash,
  IconPlus,
  IconRefresh,
} from "@tabler/icons-react";
import { FaGithub } from "react-icons/fa6";
import appIcon from "../../resources/icon.png";
import { KeyvibesService, UpdateService, events, type AppStateDTO, type PackInfo } from "./mygo";
import { APP_VERSION } from "./version";

type Tab = "home" | "soundpacks" | "settings";
type SoundpackSubTab = "keyboard" | "mouse" | "settings";

// Clickable soundpack card with embedded search dropdown
function SoundCardSelect({
  selectedPack,
  packs,
  onSelect,
  isMouse,
  onEmptyClick,
}: {
  selectedPack?: PackInfo;
  packs: PackInfo[];
  onSelect: (name: string) => void;
  isMouse?: boolean;
  onEmptyClick?: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const containerRef = useRef<HTMLDivElement>(null);
  const searchInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const handleOutside = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    if (open) {
      document.addEventListener("mousedown", handleOutside);
      setTimeout(() => searchInputRef.current?.focus(), 50);
    } else {
      setSearch("");
    }
    return () => document.removeEventListener("mousedown", handleOutside);
  }, [open]);

  if (packs.length === 0) {
    return (
      <div
        onClick={onEmptyClick}
        className="rounded-2xl bg-[var(--bg-card)] p-3.5 flex items-center justify-between shadow-sm hover:bg-[var(--bg-subtle)] transition cursor-pointer select-none"
      >
        <div className="flex items-center gap-3 min-w-0 flex-1">
          <div className="w-11 h-11 rounded-xl bg-[var(--bg-subtle)] flex items-center justify-center shrink-0 text-[var(--text-muted)] opacity-60">
            {isMouse ? <IconMouse className="w-5 h-5" /> : <IconMusic className="w-5 h-5" />}
          </div>
          <div className="truncate pr-2">
            <div className="text-sm font-semibold text-[var(--text-main)] truncate">
              No Soundpack installed
            </div>
            <div className="text-xs text-[var(--text-muted)] truncate">
              Click to install in Sound Pack tab
            </div>
          </div>
        </div>
      </div>
    );
  }

  const filteredPacks = packs.filter((p) => {
    const q = search.toLowerCase().trim();
    if (!q) return true;
    return (
      p.name.toLowerCase().includes(q) ||
      (p.author && p.author.toLowerCase().includes(q))
    );
  });

  return (
    <div className="relative" ref={containerRef}>
      {/* Clickable Sound Card Body */}
      <div
        onClick={() => setOpen(!open)}
        className="rounded-2xl bg-[var(--bg-card)] p-3.5 flex items-center justify-between shadow-sm hover:bg-[var(--bg-subtle)] transition cursor-pointer select-none"
      >
        <div className="flex items-center gap-3 min-w-0 flex-1">
          <div className="w-11 h-11 rounded-xl bg-[var(--bg-subtle)] flex items-center justify-center shrink-0 text-[var(--text-muted)]">
            {isMouse ? <IconMouse className="w-5 h-5" /> : <IconMusic className="w-5 h-5" />}
          </div>
          <div className="truncate pr-2">
            <div className="text-sm font-semibold text-[var(--text-main)] truncate">
              {selectedPack ? selectedPack.name : isMouse ? "Select mouse soundpack" : "Select soundpack"}
            </div>
            <div className="text-xs text-[var(--text-muted)] truncate">
              {selectedPack?.author ? `by ${selectedPack.author}` : "by N/A"}
            </div>
          </div>
        </div>

        <div className="text-[var(--text-muted)] pl-2 shrink-0">
          <IconChevronDown
            className={`w-4 h-4 transition-transform duration-200 ${
              open ? "rotate-180" : ""
            }`}
          />
        </div>
      </div>

      {/* Dropdown Menu with Search Input */}
      {open && (
        <div className="absolute left-0 right-0 mt-2 z-50 rounded-2xl bg-[var(--bg-card)] shadow-2xl p-2 border-0 outline-none animate-fade-in">
          <div
            className="flex items-center gap-2 px-3 py-2 mb-1 rounded-xl bg-[var(--bg-subtle)]"
            onClick={(e) => e.stopPropagation()}
          >
            <IconSearch className="w-4 h-4 text-[var(--text-muted)] shrink-0" />
            <input
              ref={searchInputRef}
              type="text"
              placeholder={isMouse ? "Search mouse soundpack..." : "Search keyboard soundpack..."}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="w-full bg-transparent text-xs text-[var(--text-main)] placeholder:text-[var(--text-muted)] outline-none"
            />
          </div>

          <div className="max-h-56 overflow-y-auto space-y-1">
            {filteredPacks.length === 0 ? (
              <div className="py-4 text-center text-xs text-[var(--text-muted)]">
                No soundpacks found
              </div>
            ) : (
              filteredPacks.map((p) => {
                const isSelected = selectedPack?.name === p.name;
                return (
                  <div
                    key={p.id || p.name}
                    onClick={() => {
                      onSelect(p.name);
                      setOpen(false);
                    }}
                    className={`flex items-center justify-between px-3 py-2.5 rounded-xl text-xs cursor-pointer transition ${
                      isSelected
                        ? "bg-indigo-500/15 text-indigo-400 font-semibold"
                        : "text-[var(--text-main)] hover:bg-[var(--bg-subtle)]"
                    }`}
                  >
                    <div className="truncate pr-2">
                      <div className="font-semibold truncate">{p.name}</div>
                      <div className="text-[11px] text-[var(--text-muted)] truncate">
                        {p.author ? `by ${p.author}` : "Standard"} • {p.keyCount} keys
                      </div>
                    </div>
                    {isSelected && <IconCheck className="w-4 h-4 shrink-0 text-indigo-400" />}
                  </div>
                );
              })
            )}
          </div>
        </div>
      )}
    </div>
  );
}

export default function App() {
  const [activeTab, setActiveTab] = useState<Tab>("home");
  const [soundpackSubTab, setSoundpackSubTab] = useState<SoundpackSubTab>("keyboard");
  const [soundpackSearch, setSoundpackSearch] = useState<string>("");
  const [showNewModal, setShowNewModal] = useState<boolean>(false);
  const [packToDelete, setPackToDelete] = useState<string | null>(null);

  const [state, setState] = useState<AppStateDTO>({
    packs: [],
    selectedPackName: "",
    volume: 1.0,
    muted: false,
    mouseVolume: 1.0,
    mouseMuted: false,
    selectedMousePackName: "",
    closeToTray: true,
    volumeBoost: false,
    startupEnabled: false,
    keyboardPacksDir: "",
    mousePacksDir: "",
  });
  const [isDark, setIsDark] = useState<boolean>(true);
  const [isDragging, setIsDragging] = useState<boolean>(false);
  const [feedbackMsg, setFeedbackMsg] = useState<string>("");
  const [autoCheckUpdates, setAutoCheckUpdates] = useState<boolean>(true);

  useEffect(() => {
    const root = document.documentElement;
    if (isDark) {
      root.classList.add("dark");
    } else {
      root.classList.remove("dark");
    }
  }, [isDark]);

  useEffect(() => {
    KeyvibesService.getState().then((s) => setState(s));
    UpdateService.automaticChecks()
      .then((enabled) => setAutoCheckUpdates(enabled))
      .catch(() => {});

    const off = events.stateChanged.on((newState) => {
      setState(newState);
    });

    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.altKey && e.key.toLowerCase() === "m") {
        e.preventDefault();
        KeyvibesService.toggleMute().then((isMuted) => {
          setState((prev) => ({ ...prev, muted: isMuted }));
        });
      }
    };
    window.addEventListener("keydown", handleKeyDown);

    return () => {
      off();
      window.removeEventListener("keydown", handleKeyDown);
    };
  }, []);

  const handleVolumeChange = (newVol: number) => {
    setState((prev) => ({ ...prev, volume: newVol }));
    KeyvibesService.setVolume(newVol);
  };

  const handleMouseVolumeChange = (newVol: number) => {
    setState((prev) => ({ ...prev, mouseVolume: newVol }));
    KeyvibesService.setMouseVolume(newVol);
  };

  const handleToggleMute = async () => {
    const isMuted = await KeyvibesService.toggleMute();
    setState((prev) => ({ ...prev, muted: isMuted }));
  };

  const handleToggleMouseMute = async () => {
    const isMuted = await KeyvibesService.toggleMouseMute();
    setState((prev) => ({ ...prev, mouseMuted: isMuted }));
  };

  const handleSelectPack = async (packName: string) => {
    const ok = await KeyvibesService.selectPack(packName);
    if (ok) {
      const freshState = await KeyvibesService.getState();
      setState(freshState);
      setFeedbackMsg(`Keyboard: ${packName}`);
      setTimeout(() => setFeedbackMsg(""), 2500);
    }
  };

  const handleSelectMousePack = async (packName: string) => {
    const ok = await KeyvibesService.selectMousePack(packName);
    if (ok) {
      const freshState = await KeyvibesService.getState();
      setState(freshState);
      setFeedbackMsg(`Mouse: ${packName}`);
      setTimeout(() => setFeedbackMsg(""), 2500);
    }
  };

  const keyboardPacks = state.packs.filter((p) => p.type !== "mouse");
  const mousePacks = state.packs.filter((p) => p.type === "mouse");

  const handleRandomizeKeyboard = () => {
    if (keyboardPacks.length <= 1) return;
    const others = keyboardPacks.filter((p) => p.name !== state.selectedPackName);
    const randomPack = others[Math.floor(Math.random() * others.length)];
    if (randomPack) {
      handleSelectPack(randomPack.name);
    }
  };

  const handleRandomizeMouse = () => {
    if (mousePacks.length <= 1) return;
    const others = mousePacks.filter((p) => p.name !== state.selectedMousePackName);
    const randomPack = others[Math.floor(Math.random() * others.length)];
    if (randomPack) {
      handleSelectMousePack(randomPack.name);
    }
  };

  const handleImportArchives = async () => {
    setShowNewModal(false);
    const count = await KeyvibesService.importArchives(soundpackSubTab);
    if (count > 0) {
      setFeedbackMsg(`Imported ${count} soundpack(s)`);
    } else {
      setFeedbackMsg("No valid soundpack imported");
    }
    setTimeout(() => setFeedbackMsg(""), 3000);
  };

  const handleImportFolder = async () => {
    setShowNewModal(false);
    const count = await KeyvibesService.importFolder(soundpackSubTab);
    if (count > 0) {
      setFeedbackMsg("Imported folder soundpack");
    } else {
      setFeedbackMsg("No valid soundpack imported");
    }
    setTimeout(() => setFeedbackMsg(""), 3000);
  };

  const handleOpenFolder = (packName: string) => {
    KeyvibesService.openSoundpackFolder(packName);
  };

  const handleReload = async () => {
    const count = await KeyvibesService.reloadSoundpacks();
    setFeedbackMsg(`Refreshed ${count} soundpacks`);
    setTimeout(() => setFeedbackMsg(""), 2500);
  };

  const handleConfirmDelete = async () => {
    if (!packToDelete) return;
    const name = packToDelete;
    setPackToDelete(null);
    const ok = await KeyvibesService.deleteSoundpack(name);
    if (ok) {
      setFeedbackMsg(`Deleted ${name}`);
      setTimeout(() => setFeedbackMsg(""), 2500);
    }
  };

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(true);
  };

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);
  };

  const handleDrop = async (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);

    const files = Array.from(e.dataTransfer.files);
    if (files.length === 0) return;

    const paths = files
      .map((f) => (f as unknown as { path?: string }).path)
      .filter((p): p is string => Boolean(p));

    if (paths.length > 0) {
      const count = await KeyvibesService.importPaths(paths, soundpackSubTab);
      if (count > 0) {
        setFeedbackMsg(`Imported ${count} pack(s) via drop`);
        setShowNewModal(false);
        setTimeout(() => setFeedbackMsg(""), 3000);
      }
    }
  };

  const currentKeyPack =
    keyboardPacks.find((p) => p.name === state.selectedPackName) || keyboardPacks[0] || state.packs[0];
  const currentMousePack =
    mousePacks.find((p) => p.name === state.selectedMousePackName) || mousePacks[0] || state.packs[0];

  const maxVolumeSlider = state.volumeBoost ? "3" : "1";

  // Filtered soundpack lists for the active subtab in Sound Pack tab
  const activeSubList = soundpackSubTab === "mouse" ? mousePacks : keyboardPacks;
  const filteredSubList = activeSubList.filter((p) => {
    const q = soundpackSearch.toLowerCase().trim();
    if (!q) return true;
    return (
      p.name.toLowerCase().includes(q) ||
      (p.author && p.author.toLowerCase().includes(q))
    );
  });

  return (
    <div
      className="flex flex-col h-screen w-screen overflow-hidden bg-[var(--bg-page)] text-[var(--text-main)] transition-colors duration-150"
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
    >
      {/* Drag & Drop Full Overlay */}
      {isDragging && (
        <div className="absolute inset-0 z-50 flex flex-col items-center justify-center bg-black/85 backdrop-blur-sm p-6 text-center pointer-events-none">
          <IconFolderPlus className="w-16 h-16 text-indigo-400 mb-3 animate-pulse" />
          <h2 className="text-xl font-bold text-white">Drop Soundpack Here</h2>
          <p className="text-sm text-zinc-400 mt-1">Accepts folder packs, .zip, and .mvs archives</p>
        </div>
      )}

      {/* Modal Dialog for + New Button */}
      {showNewModal && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-5 animate-fade-in"
          onClick={() => setShowNewModal(false)}
        >
          <div
            className="w-full max-w-sm rounded-2xl bg-[var(--bg-card)] p-5 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between pb-1">
              <h2 className="text-sm font-bold text-[var(--text-main)]">Add New Soundpack</h2>
              <button
                onClick={() => setShowNewModal(false)}
                className="p-1 rounded-lg text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
              >
                <IconX className="w-4 h-4" />
              </button>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <button
                onClick={handleImportArchives}
                className="flex items-center justify-center gap-2 py-3 px-3.5 rounded-xl bg-[var(--bg-subtle)] hover:bg-zinc-700/40 text-[var(--text-main)] font-semibold text-xs transition cursor-pointer"
              >
                <IconFileZip className="w-4 h-4 text-indigo-400 shrink-0" />
                <span>Bulk Import (.zip)</span>
              </button>

              <button
                onClick={handleImportFolder}
                className="flex items-center justify-center gap-2 py-3 px-3.5 rounded-xl bg-[var(--bg-subtle)] hover:bg-zinc-700/40 text-[var(--text-main)] font-semibold text-xs transition cursor-pointer"
              >
                <IconFolder className="w-4 h-4 text-purple-400 shrink-0" />
                <span>Import Folder</span>
              </button>
            </div>

            {/* Modal Drag & Drop Zone */}
            <div
              onClick={handleImportArchives}
              className="rounded-xl border border-dashed border-indigo-500/40 p-5 text-center bg-indigo-500/5 hover:bg-indigo-500/10 transition cursor-pointer"
            >
              <IconFolderPlus className="w-7 h-7 mx-auto text-indigo-400 mb-1.5 opacity-90" />
              <div className="text-xs font-semibold text-[var(--text-main)]">Drop soundpacks here</div>
              <p className="text-[11px] text-[var(--text-muted)] mt-0.5">
                Drop folders, .zip, or .mvs packs to install directly
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Delete Confirmation Modal */}
      {packToDelete && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-5 animate-fade-in"
          onClick={() => setPackToDelete(null)}
        >
          <div
            className="w-full max-w-sm rounded-2xl bg-[var(--bg-card)] p-5 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between pb-1">
              <h2 className="text-sm font-bold text-[var(--text-main)]">Delete Soundpack</h2>
              <button
                onClick={() => setPackToDelete(null)}
                className="p-1 rounded-lg text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
              >
                <IconX className="w-4 h-4" />
              </button>
            </div>

            <p className="text-xs text-[var(--text-muted)] leading-relaxed">
              Are you sure you want to delete <span className="font-semibold text-[var(--text-main)]">"{packToDelete}"</span>? This action cannot be undone.
            </p>

            <div className="flex items-center justify-end gap-2 pt-1">
              <button
                onClick={() => setPackToDelete(null)}
                className="py-1.5 px-3.5 rounded-xl bg-[var(--bg-subtle)] hover:bg-zinc-700/40 text-xs font-semibold text-[var(--text-main)] transition cursor-pointer"
              >
                Cancel
              </button>
              <button
                onClick={handleConfirmDelete}
                className="py-1.5 px-3.5 rounded-xl bg-red-600 hover:bg-red-500 text-xs font-semibold text-white shadow-xs transition cursor-pointer"
              >
                Delete
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Window Title Header with Top-Right Action Menu (Lighter than background) */}
      <div className="bg-[var(--bg-card)] px-5 pt-3 pb-2.5 flex items-center justify-between text-xs text-[var(--text-muted)] font-medium shadow-xs">
        <div className="flex items-center gap-2">
          <img src={appIcon} alt="Keyvibes" className="w-5 h-5 rounded-xs shrink-0" />
          <span className="font-semibold text-[var(--text-main)]">Keyvibes</span>
          <span className="text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-subtle)] text-[var(--text-muted)]">
            v{APP_VERSION}
          </span>
          <a
            href="https://github.com/YoruAkio/Keyvibes"
            target="_blank"
            rel="noreferrer"
            className="p-1 rounded-md hover:bg-[var(--bg-subtle)] text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer flex items-center"
            title="GitHub Repository"
          >
            <FaGithub className="w-3.5 h-3.5" />
          </a>
          {feedbackMsg && (
            <span className="text-[11px] text-indigo-400 font-medium ml-2 animate-fade-in">
              {feedbackMsg}
            </span>
          )}
        </div>

        <div className="flex items-center gap-1.5">
          <button
            onClick={() => KeyvibesService.minimizeWindow()}
            className="p-1 rounded-md hover:bg-[var(--bg-subtle)] text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
            title="Minimize"
          >
            <IconMinus className="w-3.5 h-3.5" />
          </button>
          <button
            onClick={() => KeyvibesService.closeWindow()}
            className="p-1 rounded-md hover:bg-red-500/20 hover:text-red-400 text-[var(--text-muted)] transition cursor-pointer"
            title="Close"
          >
            <IconX className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      {/* Main Tab Views */}
      <div className="flex-1 overflow-y-auto px-5 pb-20 pt-5 space-y-4">
        {/* TAB 1: HOME */}
        {activeTab === "home" && (
          <div className="space-y-4">
            {/* Framed Brand Banner (Home Tab only) */}
            <div className="w-full rounded-2xl bg-[var(--bg-card)] py-6 px-4 text-center shadow-sm">
              <h1 className="text-3xl font-extrabold tracking-tight text-indigo-500">
                Keyvibes
              </h1>
            </div>

            {/* KEYBOARD SECTION */}
            <div className="space-y-2">
              <div className="flex items-center justify-between text-xs font-semibold text-[var(--text-muted)] px-1">
                <div className="flex items-center gap-2 text-indigo-400">
                  <IconKeyboard className="w-4 h-4" />
                  <span className="text-[var(--text-main)] font-semibold">Keyboard</span>
                </div>
                <button
                  onClick={handleRandomizeKeyboard}
                  title="Random soundpack"
                  className="p-1 rounded-md hover:bg-[var(--bg-subtle)] text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
                >
                  <IconArrowsShuffle className="w-4 h-4" />
                </button>
              </div>

              {/* Clickable Keyboard Soundpack Card */}
              <SoundCardSelect
                selectedPack={currentKeyPack}
                packs={keyboardPacks}
                onSelect={handleSelectPack}
                onEmptyClick={() => {
                  setActiveTab("soundpacks");
                  setSoundpackSubTab("keyboard");
                }}
              />

              {/* Keyboard Volume Slider */}
              <div className="flex items-center gap-3 px-1 pt-1">
                <span className="text-xs font-bold text-indigo-400 w-11 shrink-0">
                  {Math.round(state.volume * 100)}%
                </span>
                <input
                  type="range"
                  min="0"
                  max={maxVolumeSlider}
                  step="0.01"
                  value={state.volume}
                  onChange={(e) => handleVolumeChange(parseFloat(e.target.value))}
                  style={{ color: "#818cf8" }}
                  className="flex-1 cursor-pointer"
                />
                <button
                  onClick={handleToggleMute}
                  className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
                  title="Toggle keyboard mute"
                >
                  {state.muted || state.volume === 0 ? (
                    <IconVolumeOff className="w-4 h-4 text-red-400" />
                  ) : (
                    <IconVolume className="w-4 h-4 text-indigo-400" />
                  )}
                </button>
              </div>
            </div>

            {/* MOUSE SECTION */}
            <div className="space-y-2 pt-1">
              <div className="flex items-center justify-between text-xs font-semibold text-[var(--text-muted)] px-1">
                <div className="flex items-center gap-2 text-indigo-400">
                  <IconMouse className="w-4 h-4" />
                  <span className="text-[var(--text-main)] font-semibold">Mouse</span>
                </div>
                <button
                  onClick={handleRandomizeMouse}
                  title="Random mouse pack"
                  className="p-1 rounded-md hover:bg-[var(--bg-subtle)] text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
                >
                  <IconArrowsShuffle className="w-4 h-4" />
                </button>
              </div>

              {/* Clickable Mouse Soundpack Card */}
              <SoundCardSelect
                selectedPack={currentMousePack}
                packs={mousePacks}
                onSelect={handleSelectMousePack}
                isMouse={true}
                onEmptyClick={() => {
                  setActiveTab("soundpacks");
                  setSoundpackSubTab("mouse");
                }}
              />

              {/* Mouse Volume Slider */}
              <div className="flex items-center gap-3 px-1 pt-1">
                <span className="text-xs font-bold text-indigo-400 w-11 shrink-0">
                  {Math.round(state.mouseVolume * 100)}%
                </span>
                <input
                  type="range"
                  min="0"
                  max={maxVolumeSlider}
                  step="0.01"
                  value={state.mouseVolume}
                  onChange={(e) => handleMouseVolumeChange(parseFloat(e.target.value))}
                  style={{ color: "#818cf8" }}
                  className="flex-1 cursor-pointer"
                />
                <button
                  onClick={handleToggleMouseMute}
                  className="p-1 rounded text-[var(--text-muted)] hover:text-[var(--text-main)] transition cursor-pointer"
                  title="Toggle mouse mute"
                >
                  {state.mouseMuted || state.mouseVolume === 0 ? (
                    <IconVolumeOff className="w-4 h-4 text-red-400" />
                  ) : (
                    <IconVolume className="w-4 h-4 text-indigo-400" />
                  )}
                </button>
              </div>
            </div>

            {/* MASTER TOGGLE CARD */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 flex items-center justify-between shadow-sm">
              <div className="flex items-center gap-3">
                <div className="text-indigo-400">
                  <IconVolume className="w-5 h-5" />
                </div>
                <div>
                  <div className="text-sm font-semibold text-[var(--text-main)]">Enable all sounds</div>
                  <div className="text-[11px] text-[var(--text-muted)] font-mono">Ctrl+Alt+M</div>
                </div>
              </div>

              <button
                onClick={handleToggleMute}
                className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                  !state.muted ? "bg-indigo-600" : "bg-[var(--bg-subtle)]"
                }`}
              >
                <span
                  className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-md ring-0 transition duration-200 ease-in-out ${
                    !state.muted ? "translate-x-5" : "translate-x-0"
                  }`}
                />
              </button>
            </div>
          </div>
        )}

        {/* TAB 2: SOUND PACKS */}
        {activeTab === "soundpacks" && (
          <div className="space-y-3.5">
            {/* Sub-Tabs: Keyboard | Mouse | Settings (Moderate rounding) */}
            <div className="flex items-center p-1 rounded-xl bg-[var(--bg-card)] shadow-xs">
              <button
                onClick={() => {
                  setSoundpackSubTab("keyboard");
                  setSoundpackSearch("");
                }}
                className={`flex-1 flex items-center justify-center gap-1.5 py-1.5 px-3 rounded-lg text-xs font-semibold transition cursor-pointer text-center ${
                  soundpackSubTab === "keyboard"
                    ? "bg-[var(--bg-subtle)] text-[var(--text-main)]"
                    : "text-[var(--text-muted)] hover:text-[var(--text-main)]"
                }`}
              >
                <IconKeyboard className="w-4 h-4" />
                <span>Keyboard</span>
              </button>
              <button
                onClick={() => {
                  setSoundpackSubTab("mouse");
                  setSoundpackSearch("");
                }}
                className={`flex-1 flex items-center justify-center gap-1.5 py-1.5 px-3 rounded-lg text-xs font-semibold transition cursor-pointer text-center ${
                  soundpackSubTab === "mouse"
                    ? "bg-[var(--bg-subtle)] text-[var(--text-main)]"
                    : "text-[var(--text-muted)] hover:text-[var(--text-main)]"
                }`}
              >
                <IconMouse className="w-4 h-4" />
                <span>Mouse</span>
              </button>
              <button
                onClick={() => setSoundpackSubTab("settings")}
                className={`flex-1 flex items-center justify-center gap-1.5 py-1.5 px-3 rounded-lg text-xs font-semibold transition cursor-pointer text-center ${
                  soundpackSubTab === "settings"
                    ? "bg-[var(--bg-subtle)] text-[var(--text-main)]"
                    : "text-[var(--text-muted)] hover:text-[var(--text-main)]"
                }`}
              >
                <IconSettings className="w-4 h-4" />
                <span>Settings</span>
              </button>
            </div>

            {/* Search Bar + Reload + New Button Row */}
            {soundpackSubTab !== "settings" && (
              <div className="flex items-center gap-2">
                <div className="flex-1 flex items-center gap-2 px-3 py-2 rounded-xl bg-[var(--bg-card)] shadow-xs">
                  <IconSearch className="w-4 h-4 text-[var(--text-muted)] shrink-0" />
                  <input
                    type="text"
                    placeholder={`Search ${soundpackSubTab} soundpacks...`}
                    value={soundpackSearch}
                    onChange={(e) => setSoundpackSearch(e.target.value)}
                    className="w-full bg-transparent text-xs text-[var(--text-main)] placeholder:text-[var(--text-muted)] outline-none"
                  />
                </div>

                {/* Reload Button */}
                <button
                  onClick={handleReload}
                  className="p-2 rounded-xl bg-[var(--bg-card)] hover:bg-[var(--bg-subtle)] text-[var(--text-muted)] hover:text-[var(--text-main)] shadow-xs transition cursor-pointer shrink-0"
                  title="Reload soundpacks from disk"
                >
                  <IconRefresh className="w-4 h-4" />
                </button>

                {/* New Button */}
                <button
                  onClick={() => setShowNewModal(true)}
                  className="flex items-center gap-1.5 py-2 px-3 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-xs shadow-xs transition cursor-pointer shrink-0"
                >
                  <IconPlus className="w-3.5 h-3.5" />
                  <span>New</span>
                </button>
              </div>
            )}

            {/* SUB-TAB 1 & 2: KEYBOARD & MOUSE LISTINGS */}
            {soundpackSubTab !== "settings" && (
              <div className="space-y-2">
                <div className="flex items-center justify-between text-xs font-semibold text-[var(--text-muted)] px-1">
                  <span>
                    Installed {soundpackSubTab === "mouse" ? "Mouse" : "Keyboard"} Packs (
                    {filteredSubList.length})
                  </span>
                  <button
                    onClick={() => KeyvibesService.openPacksFolder(soundpackSubTab)}
                    className="flex items-center gap-1 hover:text-[var(--text-main)] transition cursor-pointer"
                  >
                    <IconFolderOpen className="w-3.5 h-3.5" />
                    <span>Open Folder</span>
                  </button>
                </div>

                {state.packs.length === 0 ? (
                  <div className="rounded-xl bg-[var(--bg-card)] p-8 text-center shadow-xs space-y-3">
                    <IconMusic className="w-10 h-10 mx-auto text-[var(--text-muted)] opacity-60" />
                    <div>
                      <div className="text-sm font-semibold text-[var(--text-main)]">
                        No soundpacks are installed
                      </div>
                      <div className="text-xs text-[var(--text-muted)] mt-1 max-w-xs mx-auto">
                        Please install or import a soundpack to start using Keyvibes.
                      </div>
                    </div>
                    <button
                      onClick={() => setShowNewModal(true)}
                      className="inline-flex items-center gap-1.5 py-2 px-4 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-xs shadow-xs transition cursor-pointer"
                    >
                      <IconPlus className="w-4 h-4" />
                      <span>Add Soundpack</span>
                    </button>
                  </div>
                ) : filteredSubList.length === 0 ? (
                  <div className="rounded-xl bg-[var(--bg-card)] p-8 text-center shadow-xs space-y-2">
                    <IconMusic className="w-8 h-8 mx-auto text-[var(--text-muted)] opacity-60" />
                    <div className="text-xs font-medium text-[var(--text-muted)]">
                      No {soundpackSubTab} soundpacks installed yet.
                    </div>
                    <button
                      onClick={() => setShowNewModal(true)}
                      className="text-xs font-semibold text-indigo-400 hover:underline cursor-pointer"
                    >
                      Click New to import
                    </button>
                  </div>
                ) : (
                  <div className="space-y-2">
                    {filteredSubList.map((p) => {
                      return (
                        <div
                          key={p.id || p.name}
                          className="rounded-xl bg-[var(--bg-card)] p-3 flex items-center justify-between shadow-xs"
                        >
                          <div className="flex items-center gap-3 min-w-0 flex-1">
                            <div className="w-9 h-9 rounded-lg bg-[var(--bg-subtle)] text-[var(--text-muted)] flex items-center justify-center shrink-0">
                              {p.type === "mouse" ? (
                                <IconMouse className="w-4 h-4" />
                              ) : (
                                <IconMusic className="w-4 h-4" />
                              )}
                            </div>
                            <div className="truncate pr-2">
                              <div className="text-sm font-semibold text-[var(--text-main)] truncate">
                                {p.name}
                              </div>
                              <div className="text-[11px] text-[var(--text-muted)]">
                                {p.author || "Standard"} • {p.keyCount} keys
                              </div>
                            </div>
                          </div>

                          <div className="flex items-center gap-1.5 shrink-0">
                            <button
                              onClick={() => handleOpenFolder(p.name)}
                              className="flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[var(--bg-subtle)] hover:bg-zinc-700/40 text-[var(--text-muted)] hover:text-[var(--text-main)] text-xs font-medium transition cursor-pointer"
                              title="Open soundpack folder"
                            >
                              <IconFolderOpen className="w-3.5 h-3.5" />
                              <span>Open</span>
                            </button>
                            <button
                              onClick={() => setPackToDelete(p.name)}
                              className="p-1.5 rounded-lg bg-[var(--bg-subtle)] hover:bg-red-500/20 text-[var(--text-muted)] hover:text-red-400 transition cursor-pointer"
                              title="Delete soundpack"
                            >
                              <IconTrash className="w-3.5 h-3.5" />
                            </button>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </div>
            )}

            {/* SUB-TAB 3: SOUNDPACK SETTINGS */}
            {soundpackSubTab === "settings" && (
              <div className="space-y-3.5">
                <div className="rounded-xl bg-[var(--bg-card)] p-4 shadow-xs space-y-3">
                  <div className="space-y-1.5">
                    <div className="text-xs font-semibold text-[var(--text-muted)]">
                      Keyboard Soundpacks Directory
                    </div>
                    <div className="text-[11px] text-[var(--text-muted)] break-all bg-[var(--bg-subtle)] p-2 rounded-lg font-mono">
                      {state.keyboardPacksDir}
                    </div>
                    <button
                      onClick={() => KeyvibesService.openPacksFolder("keyboard")}
                      className="w-full py-2 px-3 rounded-lg bg-[var(--bg-subtle)] hover:bg-zinc-700/30 text-xs font-semibold text-[var(--text-main)] transition flex items-center justify-center gap-2 cursor-pointer"
                    >
                      <IconFolderOpen className="w-4 h-4" />
                      <span>Open Keyboard Soundpacks</span>
                    </button>
                  </div>

                  <div className="space-y-1.5 pt-1">
                    <div className="text-xs font-semibold text-[var(--text-muted)]">
                      Mouse Soundpacks Directory
                    </div>
                    <div className="text-[11px] text-[var(--text-muted)] break-all bg-[var(--bg-subtle)] p-2 rounded-lg font-mono">
                      {state.mousePacksDir}
                    </div>
                    <button
                      onClick={() => KeyvibesService.openPacksFolder("mouse")}
                      className="w-full py-2 px-3 rounded-lg bg-[var(--bg-subtle)] hover:bg-zinc-700/30 text-xs font-semibold text-[var(--text-main)] transition flex items-center justify-center gap-2 cursor-pointer"
                    >
                      <IconFolderOpen className="w-4 h-4" />
                      <span>Open Mouse Soundpacks</span>
                    </button>
                  </div>
                </div>

                <div className="rounded-xl bg-[var(--bg-card)] p-4 shadow-xs space-y-2 text-xs text-[var(--text-muted)]">
                  <div className="font-semibold text-[var(--text-main)]">Soundpack Support</div>
                  <p>
                    Keyboard packs are stored in your soundpacks folder, and mouse click packs in your mousepacks folder. Keyvibes automatically loads both categories.
                  </p>
                </div>
              </div>
            )}
          </div>
        )}

        {/* TAB 3: SETTINGS */}
        {activeTab === "settings" && (
          <div className="space-y-4">
            {/* Appearance Settings */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 shadow-sm space-y-3">
              <div className="text-xs font-semibold text-[var(--text-muted)]">
                Appearance
              </div>
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-semibold text-[var(--text-main)]">Dark Mode</div>
                  <div className="text-xs text-[var(--text-muted)]">High contrast dark gray interface</div>
                </div>
                <button
                  onClick={() => setIsDark(!isDark)}
                  className="p-2 rounded-xl bg-[var(--bg-subtle)] text-[var(--text-main)] transition cursor-pointer"
                >
                  {isDark ? (
                    <IconMoon className="w-5 h-5 text-indigo-400" />
                  ) : (
                    <IconSun className="w-5 h-5 text-amber-500" />
                  )}
                </button>
              </div>
            </div>

            {/* Volume Boost Setting */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 shadow-sm space-y-3">
              <div className="text-xs font-semibold text-[var(--text-muted)]">
                Audio Amplification
              </div>
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-semibold text-[var(--text-main)]">Volume Boost (300%)</div>
                  <div className="text-xs text-[var(--text-muted)]">
                    Allow sliders to boost sound volume up to 300%
                  </div>
                </div>
                <button
                  onClick={() => {
                    const next = !state.volumeBoost;
                    setState((prev) => ({
                      ...prev,
                      volumeBoost: next,
                      volume: !next && prev.volume > 1.0 ? 1.0 : prev.volume,
                      mouseVolume: !next && prev.mouseVolume > 1.0 ? 1.0 : prev.mouseVolume,
                    }));
                    KeyvibesService.setVolumeBoost(next);
                  }}
                  className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                    state.volumeBoost ? "bg-indigo-600" : "bg-[var(--bg-subtle)]"
                  }`}
                >
                  <span
                    className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-md ring-0 transition duration-200 ease-in-out ${
                      state.volumeBoost ? "translate-x-5" : "translate-x-0"
                    }`}
                  />
                </button>
              </div>
            </div>

            {/* Start at Login Setting */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 shadow-sm space-y-3">
              <div className="text-xs font-semibold text-[var(--text-muted)]">
                Startup
              </div>
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-semibold text-[var(--text-main)]">Start at Login</div>
                  <div className="text-xs text-[var(--text-muted)]">
                    Launch Keyvibes automatically when you sign in
                  </div>
                </div>
                <button
                  onClick={() => {
                    const next = !state.startupEnabled;
                    setState((prev) => ({ ...prev, startupEnabled: next }));
                    KeyvibesService.setStartupEnabled(next).then((ok) => {
                      if (!ok) {
                        setFeedbackMsg("Could not update startup setting");
                        setTimeout(() => setFeedbackMsg(""), 3000);
                      }
                    });
                  }}
                  className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                    state.startupEnabled ? "bg-indigo-600" : "bg-[var(--bg-subtle)]"
                  }`}
                >
                  <span
                    className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-md ring-0 transition duration-200 ease-in-out ${
                      state.startupEnabled ? "translate-x-5" : "translate-x-0"
                    }`}
                  />
                </button>
              </div>
            </div>

            {/* Close to Tray Setting */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 shadow-sm space-y-3">
              <div className="text-xs font-semibold text-[var(--text-muted)]">
                System Tray Behavior
              </div>
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-semibold text-[var(--text-main)]">Close to Tray</div>
                  <div className="text-xs text-[var(--text-muted)]">
                    Keep Keyvibes running in the tray when closing
                  </div>
                </div>
                <button
                  onClick={() => {
                    const next = !state.closeToTray;
                    setState((prev) => ({ ...prev, closeToTray: next }));
                    KeyvibesService.setCloseToTray(next);
                  }}
                  className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                    state.closeToTray ? "bg-indigo-600" : "bg-[var(--bg-subtle)]"
                  }`}
                >
                  <span
                    className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-md ring-0 transition duration-200 ease-in-out ${
                      state.closeToTray ? "translate-x-5" : "translate-x-0"
                    }`}
                  />
                </button>
              </div>
            </div>

            {/* Soundpacks Location */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 shadow-sm space-y-3">
              <div className="text-xs font-semibold text-[var(--text-muted)]">
                Data Storage
              </div>
              <div className="space-y-2">
                <button
                  onClick={() => KeyvibesService.openPacksFolder("keyboard")}
                  className="w-full py-2.5 px-3.5 rounded-xl bg-[var(--bg-subtle)] hover:bg-zinc-700/30 text-xs font-semibold text-[var(--text-main)] transition flex items-center justify-between cursor-pointer"
                >
                  <span className="flex items-center gap-2">
                    <IconKeyboard className="w-4 h-4 text-indigo-400" />
                    <span>Keyboard Soundpacks (~/.local/share/keyvibes/soundpacks)</span>
                  </span>
                  <IconFolderOpen className="w-4 h-4 text-[var(--text-muted)]" />
                </button>
                <button
                  onClick={() => KeyvibesService.openPacksFolder("mouse")}
                  className="w-full py-2.5 px-3.5 rounded-xl bg-[var(--bg-subtle)] hover:bg-zinc-700/30 text-xs font-semibold text-[var(--text-main)] transition flex items-center justify-between cursor-pointer"
                >
                  <span className="flex items-center gap-2">
                    <IconMouse className="w-4 h-4 text-indigo-400" />
                    <span>Mouse Soundpacks (~/.local/share/keyvibes/mousepacks)</span>
                  </span>
                  <IconFolderOpen className="w-4 h-4 text-[var(--text-muted)]" />
                </button>
              </div>
            </div>

            {/* Software Updates */}
            <div className="rounded-2xl bg-[var(--bg-card)] p-4 shadow-sm space-y-3">
              <div className="text-xs font-semibold text-[var(--text-muted)]">
                Updates
              </div>
              <div className="flex items-center justify-between gap-3">
                <div className="min-w-0">
                  <div className="text-sm font-semibold text-[var(--text-main)]">
                    Keyvibes Version
                  </div>
                  <div className="text-xs text-[var(--text-muted)]">
                    Current version v{APP_VERSION}
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    UpdateService.checkForUpdates();
                  }}
                  className="inline-flex items-center gap-1.5 py-2 px-3 rounded-xl bg-[var(--bg-subtle)] hover:bg-zinc-700/30 text-xs font-semibold text-[var(--text-main)] transition shrink-0 cursor-pointer"
                >
                  <IconRefresh className="w-3.5 h-3.5" />
                  <span>Check for Updates</span>
                </button>
              </div>
              <div className="flex items-center justify-between pt-1">
                <div>
                  <div className="text-sm font-semibold text-[var(--text-main)]">
                    Automatic Update Checks
                  </div>
                  <div className="text-xs text-[var(--text-muted)]">
                    Check for updates automatically in the background
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    const next = !autoCheckUpdates;
                    setAutoCheckUpdates(next);
                    UpdateService.setAutomaticChecks(next);
                  }}
                  className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                    autoCheckUpdates ? "bg-indigo-600" : "bg-[var(--bg-subtle)]"
                  }`}
                >
                  <span
                    className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-md ring-0 transition duration-200 ease-in-out ${
                      autoCheckUpdates ? "translate-x-5" : "translate-x-0"
                    }`}
                  />
                </button>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Fixed Bottom 3-Tab Dock */}
      <div className="fixed bottom-0 left-0 right-0 z-40 bg-[var(--bg-card)] px-6 py-2.5 flex items-center justify-around shadow-lg">
        <button
          onClick={() => setActiveTab("home")}
          className={`flex flex-col items-center gap-1 py-1 px-4 rounded-xl transition cursor-pointer ${
            activeTab === "home"
              ? "text-indigo-400 font-bold"
              : "text-[var(--text-muted)] hover:text-[var(--text-main)]"
          }`}
        >
          <IconHome className="w-5 h-5" />
          <span className="text-[11px]">Home</span>
        </button>

        <button
          onClick={() => setActiveTab("soundpacks")}
          className={`flex flex-col items-center gap-1 py-1 px-4 rounded-xl transition cursor-pointer ${
            activeTab === "soundpacks"
              ? "text-indigo-400 font-bold"
              : "text-[var(--text-muted)] hover:text-[var(--text-main)]"
          }`}
        >
          <IconMusic className="w-5 h-5" />
          <span className="text-[11px]">Sound Pack</span>
        </button>

        <button
          onClick={() => setActiveTab("settings")}
          className={`flex flex-col items-center gap-1 py-1 px-4 rounded-xl transition cursor-pointer ${
            activeTab === "settings"
              ? "text-indigo-400 font-bold"
              : "text-[var(--text-muted)] hover:text-[var(--text-main)]"
          }`}
        >
          <IconSettings className="w-5 h-5" />
          <span className="text-[11px]">Settings</span>
        </button>
      </div>
    </div>
  );
}
