import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import { useApiToken } from './hooks/useApiToken';
import { AppLayout } from './components/AppLayout';
import { AccountPage } from './pages/AccountPage';
import { SharePage } from './pages/SharePage';
import { HistoryPage } from './pages/HistoryPage';
import './App.css';

function App() {
  const { token, modal, showTokenModal } = useApiToken();

  if (!token) {
    return (
      <ConfigProvider locale={zhCN}>
        {modal}
      </ConfigProvider>
    );
  }

  return (
    <ConfigProvider locale={zhCN}>
      <Router>
        <AppLayout onEditToken={showTokenModal}>
          <Routes>
            <Route path="/" element={<AccountPage />} />
            <Route path="/share" element={<SharePage />} />
            <Route path="/history" element={<HistoryPage />} />
          </Routes>
        </AppLayout>
        {modal}
      </Router>
    </ConfigProvider>
  );
}

export default App;
