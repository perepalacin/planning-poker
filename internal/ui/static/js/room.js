(() => {
  let seconds = 0;

  setInterval(() => {
    const el = document.getElementById("explanation-timer-value");
    if (!el) return;

    seconds += 1;
    const mins = String(Math.floor(seconds / 60)).padStart(2, "0");
    const secs = String(seconds % 60).padStart(2, "0");
    el.textContent = `${mins}:${secs}`;
  }, 1000);
})();
