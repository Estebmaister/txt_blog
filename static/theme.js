(() => {
  const themeStorageKey = "txt-blog-theme";
  const fontScaleStorageKey = "txt-blog-font-scale";
  const fontScales = [0.9, 1, 1.1, 1.2, 1.35];
  const defaultFontScale = 1;
  const root = document.documentElement;

  function storedTheme() {
    try {
      const theme = window.localStorage.getItem(themeStorageKey);
      if (theme === "light" || theme === "dark") {
        return theme;
      }
    } catch {
      return "";
    }
    return "";
  }

  function preferredTheme() {
    const saved = storedTheme();
    if (saved) {
      return saved;
    }
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches
      ? "dark"
      : "light";
  }

  function applyTheme(theme) {
    const nextTheme = theme === "dark" ? "dark" : "light";
    root.dataset.theme = nextTheme;

    const label = nextTheme === "dark" ? "Switch to light theme" : "Switch to dark theme";
    document.querySelectorAll("[data-theme-toggle]").forEach((button) => {
      button.setAttribute("aria-label", label);
      button.setAttribute("aria-pressed", nextTheme === "dark" ? "true" : "false");
      button.setAttribute("title", label);
    });
  }

  function nearestFontScale(value) {
    const parsed = Number(value);
    if (!Number.isFinite(parsed)) {
      return defaultFontScale;
    }

    return fontScales.reduce((nearest, scale) => (
      Math.abs(scale - parsed) < Math.abs(nearest - parsed) ? scale : nearest
    ), defaultFontScale);
  }

  function storedFontScale() {
    try {
      const saved = window.localStorage.getItem(fontScaleStorageKey);
      if (!saved) {
        return defaultFontScale;
      }
      return nearestFontScale(saved);
    } catch {
      return defaultFontScale;
    }
  }

  function fontScaleIndex(scale) {
    return fontScales.indexOf(nearestFontScale(scale));
  }

  function applyFontScale(scale) {
    const nextScale = nearestFontScale(scale);
    const index = fontScaleIndex(nextScale);

    root.dataset.readerScale = String(nextScale);
    root.style.setProperty("--reader-font-scale", String(nextScale));

    document.querySelectorAll("[data-font-decrease]").forEach((button) => {
      button.disabled = index === 0;
    });
    document.querySelectorAll("[data-font-increase]").forEach((button) => {
      button.disabled = index === fontScales.length - 1;
    });
  }

  function saveFontScale(scale) {
    const nextScale = nearestFontScale(scale);
    try {
      window.localStorage.setItem(fontScaleStorageKey, String(nextScale));
    } catch {
      // The visual control still works when storage is unavailable.
    }
    applyFontScale(nextScale);
  }

  applyTheme(preferredTheme());
  applyFontScale(storedFontScale());

  document.addEventListener("DOMContentLoaded", () => {
    applyTheme(root.dataset.theme);
    applyFontScale(root.dataset.readerScale);

    document.querySelectorAll("[data-theme-toggle]").forEach((button) => {
      button.addEventListener("click", () => {
        const nextTheme = root.dataset.theme === "dark" ? "light" : "dark";
        try {
          window.localStorage.setItem(themeStorageKey, nextTheme);
        } catch {
          // The visual toggle still works when storage is unavailable.
        }
        applyTheme(nextTheme);
      });
    });

    document.querySelectorAll("[data-font-decrease]").forEach((button) => {
      button.addEventListener("click", () => {
        const index = fontScaleIndex(root.dataset.readerScale);
        saveFontScale(fontScales[Math.max(0, index - 1)]);
      });
    });

    document.querySelectorAll("[data-font-increase]").forEach((button) => {
      button.addEventListener("click", () => {
        const index = fontScaleIndex(root.dataset.readerScale);
        saveFontScale(fontScales[Math.min(fontScales.length - 1, index + 1)]);
      });
    });

    document.querySelectorAll("[data-font-reset]").forEach((button) => {
      button.addEventListener("click", () => {
        saveFontScale(defaultFontScale);
      });
    });
  });
})();
