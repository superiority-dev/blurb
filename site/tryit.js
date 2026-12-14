"use strict";

// blurb.wasm is main.go, compiled to WebAssembly by make site.
// wasm_exec.js, which ships with Go, defines the Go class that runs it.
// Running it sets the global function blurbHash, which show calls.
const go = new Go();
const ready = WebAssembly.instantiateStreaming(fetch("blurb.wasm"), go.importObject)
  .then((source) => { go.run(source.instance); });

const byId = (id) => document.getElementById(id);
const sampleButtons = document.querySelectorAll(".samples button");
let originalURL = "";

async function show(name, bytes, url) {
  await ready;
  const res = blurbHash(bytes);

  if (originalURL.startsWith("blob:")) {
    URL.revokeObjectURL(originalURL);
  }
  originalURL = url;

  byId("result").hidden = false;
  byId("name").textContent = name;
  byId("error").hidden = !res.error;
  byId("cards").hidden = Boolean(res.error);
  byId("meta").hidden = Boolean(res.error);
  if (res.error) {
    byId("error").textContent = `This image cannot be hashed: ${res.error}`;
    return;
  }

  byId("cards").style.setProperty("--aspect", `${res.width} / ${res.height}`);
  byId("original").src = url;
  byId("color-tile").style.background = res.color;
  byId("color").textContent = res.color;
  byId("lqip-tile").src = res.lqip;
  byId("lqip").textContent = res.lqip;
  byId("thumbhash-tile").src = res.thumbhash_preview;
  byId("thumbhash").textContent = res.thumbhash;
  byId("blurhash-tile").src = res.blurhash_preview;
  byId("blurhash").textContent = res.blurhash;
  byId("meta").textContent = `${res.format}, ${res.width} x ${res.height}, ${bytes.length} bytes` +
    (res.has_alpha ? ", may be transparent" : "");
}

function press(pressed) {
  for (const button of sampleButtons) {
    button.setAttribute("aria-pressed", String(button === pressed));
  }
}

for (const button of sampleButtons) {
  button.addEventListener("click", async () => {
    press(button);
    const src = button.dataset.src;
    const bytes = new Uint8Array(await (await fetch(src)).arrayBuffer());
    await show(src.split("/").pop(), bytes, src);
  });
}

async function showFile(file) {
  if (!file) {
    return;
  }
  press(null);
  const bytes = new Uint8Array(await file.arrayBuffer());
  await show(file.name, bytes, URL.createObjectURL(file));
}

// Keeps the browser from opening a file dropped outside the drop area.
window.addEventListener("dragover", (event) => event.preventDefault());
window.addEventListener("drop", (event) => event.preventDefault());

byId("file").addEventListener("change", (event) => showFile(event.target.files[0]));

const drop = byId("drop");
drop.addEventListener("dragover", (event) => {
  event.preventDefault();
  drop.classList.add("over");
});
drop.addEventListener("dragleave", () => drop.classList.remove("over"));
drop.addEventListener("drop", (event) => {
  event.preventDefault();
  drop.classList.remove("over");
  showFile(event.dataTransfer.files[0]);
});

sampleButtons[0].click();
