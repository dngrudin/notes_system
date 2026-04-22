import { QueryClient, QueryClientProvider } from "react-query";
import { Layout } from "@components/App.styled"
import { ThemeProvider } from "styled-components";
import { useThemeMode } from "./contexts/ThemeModeContext";
import { darkTheme, theme } from "@theme/theme";
import GlobalCSS from '@components/globalCss';
import { Navbar } from "./NavBar/NavBar";
import { Route, Routes } from "react-router-dom";
import { Notes } from "./Notes/Notes";
import Login from "./Login/Login";
import ProtectedRoute from "./Route/ProtectedRoute";
import { AuthProvider } from "./contexts/AuthContext";
import { loginPage, rootPage } from "@lib/paths";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      onError(error) {
        alert(error)
      }
    },
    mutations: {
      onError(error) {
        alert(error)
      }
    }
  }
});

const App = () => {
  const { isDarkMode } = useThemeMode();

  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <ThemeProvider theme={isDarkMode ? darkTheme : theme}>
          <GlobalCSS />
          <Layout>
            <Routes>
              <Route path={loginPage} element={<Login />} />
              <Route path={rootPage} element={
                <ProtectedRoute>
                  <Navbar />
                  <Notes />
                </ProtectedRoute>
              } />
            </Routes>
          </Layout>
        </ThemeProvider>
      </AuthProvider>
    </QueryClientProvider>
  )
}

export default App;
