"use client";

import { useEffect } from "react";

/** Service worker'ı yalnızca production build'de kaydeder (dev'de HMR ile çakışmasın). */
export function PwaRegister() {
  useEffect(() => {
    if (process.env.NODE_ENV !== "production") return;
    if (!("serviceWorker" in navigator)) return;
    navigator.serviceWorker.register("/sw.js").catch((err) => {
      console.error("Service worker kaydedilemedi", err);
    });
  }, []);
  return null;
}
