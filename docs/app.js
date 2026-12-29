"use strict";

const root = document.documentElement;
const themeButton = document.querySelector(".theme-toggle");
const searchInput = document.querySelector("#docs-search");
const searchEmpty = document.querySelector("#search-empty");
const sidebar = document.querySelector("#sidebar");
const menuButton = document.querySelector(".menu-toggle");
const backdrop = document.querySelector(".mobile-backdrop");
const toast = document.querySelector(".toast");
const navLinks = [...document.querySelectorAll(".side-nav .nav-link")];
const tocLinks = [...document.querySelectorAll(".toc-link")];
const sectionLinks = [...navLinks, ...tocLinks];
const sections = [...document.querySelectorAll(".doc-section")];
let toastTimer;

function setTheme(theme) {
  root.dataset.theme = theme;
  const isLight = theme === "light";
  themeButton.setAttribute("aria-pressed", String(isLight));
  themeButton.setAttribute("aria-label", `Switch to ${isLight ? "dark" : "light"} theme`);
  document.querySelector('meta[name="theme-color"]').content = isLight ? "#dbd9d6" : "#000000";
  try {
    localStorage.setItem("godsx-docs-theme", theme);
  } catch {
    // Theme switching remains available when storage is disabled.
  }
}

try {
  const savedTheme = localStorage.getItem("godsx-docs-theme");
  if (savedTheme === "light" || savedTheme === "dark") {
    root.dataset.theme = savedTheme;
  }
} catch {
  // Use the default theme when storage is disabled.
}
setTheme(root.dataset.theme === "light" ? "light" : "dark");

themeButton.addEventListener("click", () => {
  setTheme(root.dataset.theme === "dark" ? "light" : "dark");
});

function setMenuOpen(open) {
  sidebar.classList.toggle("open", open);
  menuButton.setAttribute("aria-expanded", String(open));
  menuButton.setAttribute("aria-label", open ? "Close documentation menu" : "Open documentation menu");
  backdrop.hidden = !open;
}

menuButton.addEventListener("click", () => {
  setMenuOpen(!sidebar.classList.contains("open"));
});
backdrop.addEventListener("click", () => setMenuOpen(false));
sectionLinks.forEach((link) => {
  link.addEventListener("click", () => {
    if (window.matchMedia("(max-width: 760px)").matches) {
      setMenuOpen(false);
    }
  });
});

function filterNavigation() {
  const query = searchInput.value.trim().toLocaleLowerCase();
  let visibleCount = 0;
  for (const link of navLinks) {
    const searchableText = `${link.textContent} ${link.dataset.search || ""}`.toLocaleLowerCase();
    const visible = !query || searchableText.includes(query);
    link.hidden = !visible;
    if (visible) visibleCount++;
  }

  for (const label of document.querySelectorAll(".side-nav .nav-label")) {
    let hasVisibleLink = false;
    for (let item = label.nextElementSibling; item && !item.classList.contains("nav-label"); item = item.nextElementSibling) {
      if (item.classList.contains("nav-link") && !item.hidden) {
        hasVisibleLink = true;
        break;
      }
    }
    label.hidden = !hasVisibleLink;
  }
  searchEmpty.hidden = !query || visibleCount > 0;
}

searchInput.addEventListener("input", filterNavigation);
searchInput.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    searchInput.value = "";
    filterNavigation();
    searchInput.blur();
  }
});

document.addEventListener("keydown", (event) => {
  const isTyping = event.target instanceof HTMLElement &&
    (event.target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(event.target.tagName));
  if (!isTyping && (event.key === "/" || ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k"))) {
    event.preventDefault();
    searchInput.focus();
  }
  if (event.key === "Escape" && sidebar.classList.contains("open")) {
    setMenuOpen(false);
    menuButton.focus();
  }
});

function setActiveSection(id) {
  for (const link of sectionLinks) {
    const active = link.hash === `#${id}`;
    link.classList.toggle("active", active);
    if (active && link.classList.contains("nav-link")) {
      link.setAttribute("aria-current", "location");
    } else {
      link.removeAttribute("aria-current");
    }
  }
}

if ("IntersectionObserver" in window) {
  const observer = new IntersectionObserver((entries) => {
    const visible = entries
      .filter((entry) => entry.isIntersecting)
      .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
    if (visible.length) setActiveSection(visible[0].target.id);
  }, {
    rootMargin: "-18% 0px -68% 0px",
    threshold: 0,
  });
  sections.forEach((section) => observer.observe(section));
}

function showToast(message) {
  toast.textContent = message;
  toast.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => toast.classList.remove("show"), 1800);
}

async function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    await navigator.clipboard.writeText(text);
    return;
  }
  const temporary = document.createElement("textarea");
  temporary.value = text;
  temporary.setAttribute("readonly", "");
  temporary.style.position = "fixed";
  temporary.style.opacity = "0";
  document.body.append(temporary);
  temporary.select();
  const copied = document.execCommand("copy");
  temporary.remove();
  if (!copied) throw new Error("Copy command was not available");
}

for (const button of document.querySelectorAll(".copy-button")) {
  button.addEventListener("click", async () => {
    try {
      await copyText(button.dataset.copy);
      button.classList.add("copied");
      button.innerHTML = "Copied <span aria-hidden=\"true\">✓</span>";
      showToast("Copied to clipboard");
      setTimeout(() => {
        button.classList.remove("copied");
        button.innerHTML = "Copy <span aria-hidden=\"true\">⧉</span>";
      }, 1600);
    } catch {
      showToast("Could not copy. Select the code and copy it manually.");
    }
  });
}
