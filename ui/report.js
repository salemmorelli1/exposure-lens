(() => {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const buttons = Array.from(document.querySelectorAll(".item"));
  const articles = Array.from(document.querySelectorAll("[data-detail]"));
  const metrics = Array.from(document.querySelectorAll(".metric"));
  const ring = $("donut"),
    NS = "http://www.w3.org/2000/svg";
  const arc = (2 * Math.PI * 27) / buttons.length;
  const order = ["Action", "Review", "Unknown", "Passed"];
  buttons.forEach((b, i) => {
    const part = document.createElementNS(NS, "circle");
    part.setAttribute("cx", "32");
    part.setAttribute("cy", "32");
    part.setAttribute("r", "27");
    part.setAttribute("stroke-width", "5.3");
    part.setAttribute("stroke-dasharray", String(arc - 2.1) + " 280");
    part.setAttribute("transform", "rotate(" + String(-90 + (i * 360) / buttons.length) + " 32 32)");
    part.setAttribute("class", b.dataset.status);
    ring.append(part);
  });
  document.querySelectorAll("time").forEach((el) => {
    const d = new Date(el.dateTime);
    if (!isNaN(+d))
      el.textContent = d.toLocaleString("en-US", {
        month: "short",
        day: "numeric",
        year: "numeric",
        hour: "numeric",
        minute: "2-digit",
        second: "2-digit",
        timeZoneName: "short",
      });
  });
  let selected = buttons[0].dataset.id,
    status = "all";
  const topOfList = document.querySelector(".list");
  function draw(reset = false) {
    let visible = [];
    buttons.forEach((b) => {
      b.hidden =
        !(status === "all" || b.dataset.status === status) ||
        !($("category").value === "all" || b.dataset.cat === $("category").value);
      if (!b.hidden) visible.push(b);
    });
    if (!visible.some((b) => b.dataset.id === selected))
      selected = visible.length ? visible[0].dataset.id : "";
    buttons.forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.id === selected)));
    articles.forEach((a) => a.classList.toggle("selected", a.dataset.detail === selected));
    metrics.forEach((b) => b.setAttribute("aria-pressed", String(status === b.dataset.filter)));
    $("empty").hidden = visible.length !== 0;
    $("count").textContent = visible.length;
    $("position").textContent = String(visible.length) + " of " + String(buttons.length) + " checks shown";
    $("reset").disabled = status === "all" && $("category").value === "all";
    if (reset) topOfList.scrollTop = 0;
  }
  for (const b of buttons)
    b.onclick = () => {
      selected = b.dataset.id;
      draw();
      if (matchMedia("(max-width:850px)").matches) {
        $("detail").scrollIntoView({ block: "start" });
        $("detail").focus({ preventScroll: true });
      }
    };
  for (const m of metrics) {
    if (m.dataset.filter !== "all") m.style.order = 1 + order.indexOf(m.dataset.filter);
    m.onclick = () => {
      status = status === m.dataset.filter ? "all" : m.dataset.filter;
      $("category").value = "all";
      selected = "";
      draw(true);
    };
  }
  $("category").onchange = () => {
    selected = "";
    draw(true);
  };
  $("reset").onclick = () => {
    status = "all";
    $("category").value = "all";
    selected = "";
    draw(true);
  };
  $("how").onclick = () => $("instructions").showModal();
  $("close").onclick = () => $("instructions").close();
  $("printBtn").onclick = () => window.print();
  draw();
  document.documentElement.classList.add("interactive");
})();
