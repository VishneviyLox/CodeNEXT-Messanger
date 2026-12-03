
import AuthPage from './components/AuthPage'
import './App.css'
import { Route, Routes, Navigate } from 'react-router-dom'
import ProfilePage from './components/ProfilePage'

function App() {

  return (
    <Routes>
      <Route path="/" element={<Navigate to="/auth" />} />
      <Route path='/auth' element={<AuthPage />}/>
      <Route path='/ProfilePage' element={<ProfilePage/>}/>
    </Routes>
  )
}

export default App
