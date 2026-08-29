const API_NAME = "wireguardAllowedIPs";
const READY_EVENT = "wireguard-allowed-ips:ready";
const WASM_URL = new URL("./wireguard.wasm", import.meta.url);

const form = document.getElementById("calculator");
const submitButton = document.getElementById("calculate-button");
const resultBox = document.getElementById("final-allowed-ips");

let calculator;

function renderResult(message, kind) {
    resultBox.classList.remove("alert-success", "alert-error", "alert-info");
    resultBox.classList.add(kind);
    resultBox.textContent = message;
    resultBox.hidden = false;
}

async function instantiate(go) {
    const response = await fetch(WASM_URL);
    if (!response.ok) {
        throw new Error(`failed to fetch WebAssembly: HTTP ${response.status}`);
    }

    if (WebAssembly.instantiateStreaming) {
        try {
            return await WebAssembly.instantiateStreaming(response.clone(), go.importObject);
        } catch (error) {
            console.warn("Streaming WebAssembly instantiation failed; falling back to ArrayBuffer.", error);
        }
    }

    return WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
}

async function loadCalculator() {
    const go = new Go();
    const {instance} = await instantiate(go);

    let readyHandler;
    const ready = new Promise(resolve => {
        readyHandler = resolve;
        globalThis.addEventListener(READY_EVENT, readyHandler, {once: true});
    });
    const exited = go.run(instance).then(() => {
        throw new Error("Go WebAssembly runtime exited unexpectedly");
    });
    exited.catch(error => {
        submitButton.disabled = true;
        renderResult(error.message, "alert-error");
    });

    try {
        await Promise.race([ready, exited]);
    } finally {
        globalThis.removeEventListener(READY_EVENT, readyHandler);
    }

    const api = globalThis[API_NAME];
    if (!api || typeof api.calculate !== "function") {
        throw new Error("WebAssembly calculator API is unavailable");
    }

    return api;
}

form.addEventListener("submit", event => {
    event.preventDefault();
    if (!calculator) {
        return;
    }

    const allowed = document.getElementById("allowed-ips").value;
    const disallowed = document.getElementById("disallowed-ips").value;
    const result = calculator.calculate(allowed, disallowed);

    if (result.error) {
        renderResult(result.error, "alert-error");
        return;
    }

    renderResult(`AllowedIPs = ${result.allowedIPs}`, "alert-success");
});

form.setAttribute("aria-busy", "true");
try {
    calculator = await loadCalculator();
    submitButton.disabled = false;
} catch (error) {
    console.error(error);
    renderResult("Unable to start the WebAssembly calculator.", "alert-error");
} finally {
    form.removeAttribute("aria-busy");
}
