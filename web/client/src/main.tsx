import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import Layout from './components/Layouts/Layout.tsx'
import Navbar from './components/Layouts/Navbar.tsx'
import Footer from './components/Layouts/Footer.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Layout>
      <Navbar />
      <App />
      <Footer />
    </Layout>
  </StrictMode>,
)
