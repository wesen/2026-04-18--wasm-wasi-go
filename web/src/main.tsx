import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import { TableOfContents } from "./pages/TableOfContents";
import { Chapter } from "./pages/Chapter";
import "./index.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<TableOfContents />} />
        <Route path="/ch/:slug" element={<Chapter />} />
      </Routes>
    </BrowserRouter>
  </React.StrictMode>,
);
