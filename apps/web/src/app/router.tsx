import { Route, Routes } from "react-router-dom";
import { AiRecommendPage } from "../pages/AiRecommendPage";
import { DashboardPage } from "../pages/DashboardPage";
import { MoviesPage } from "../pages/MoviesPage";
import { RecommendationsPage } from "../pages/RecommendationsPage";
import { SettingsPage } from "../pages/SettingsPage";
import { ShowsPage } from "../pages/ShowsPage";

export function AppRouter() {
  return (
    <Routes>
      <Route path="/" element={<DashboardPage />} />
      <Route path="/ai" element={<AiRecommendPage />} />
      <Route path="/recommendations" element={<RecommendationsPage />} />
      <Route path="/movies" element={<MoviesPage />} />
      <Route path="/shows" element={<ShowsPage />} />
      <Route path="/settings" element={<SettingsPage />} />
    </Routes>
  );
}
