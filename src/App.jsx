import Sidebar from './components/Sidebar'
import TopNavbar from './components/TopNavbar'
import Dashboard from './pages/Dashboard'
import './App.css'
function App() {


  return (
    <>
      <Sidebar />
      <div className="main-wrapper">
        <TopNavbar />
        <main className="content-area">
          <Dashboard />
        </main>
      </div>
    </>
  )
}

export default App
