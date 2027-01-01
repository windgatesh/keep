import { createElement } from "react";

export function Backdrop() {
  return (
    <>
      <script async src="/wind.js" />
      {createElement("wind-field", { "aria-hidden": true, className: "pointer-events-none fixed inset-0 -z-10 animate-fade" })}
    </>
  );
}
