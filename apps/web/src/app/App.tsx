import { AppRouter } from "./router";
import { AppLayout } from "../layouts/AppLayout";

export function App() {
  return (
    <AppLayout>
      <AppRouter />
    </AppLayout>
  );
}
