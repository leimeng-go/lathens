import { BrowserRouter as Router, Routes, Route } from 'react-router-dom'
import AppLayout from './components/AppLayout'
import Home from './pages/Home'
import Catalog from './pages/Catalog'
import Import from './pages/Import'
import ProxyDownload from './pages/ProxyDownload'
import System from './pages/System'
import Logs from './pages/Logs'
import Config from './pages/Config'

function App() {
  return (
    <Router basename="/web">
      <Routes>
        <Route path="/" element={<AppLayout />}>
          <Route index element={<Home />} />
          <Route path="catalog" element={<Catalog />} />
          <Route path="import" element={<Import />} />
          <Route path="proxy-download" element={<ProxyDownload />} />
          <Route path="system" element={<System />} />
          <Route path="logs" element={<Logs />} />
          <Route path="config" element={<Config />} />
        </Route>
      </Routes>
    </Router>
  )
}

export default App
