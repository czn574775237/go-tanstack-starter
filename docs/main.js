for (const button of document.querySelectorAll("[data-copy]")) {
  button.addEventListener("click", async () => {
    const source = document.getElementById(button.dataset.copy);
    if (!source) return;
    try {
      await navigator.clipboard.writeText(source.innerText);
      button.textContent = "Copied";
      button.disabled = true;
      setTimeout(() => {
        button.textContent = "Copy";
        button.disabled = false;
      }, 1600);
    } catch {
      button.textContent = "Select to copy";
      setTimeout(() => { button.textContent = "Copy"; }, 1600);
    }
  });
}
