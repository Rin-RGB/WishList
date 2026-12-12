import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'

import { AuthProvider, useAuth } from './context/AuthContext'

import Header from './components/Header/Header'

import MyWishlists from './pages/MyWishlists/MyWishlists'
import WishlistDetails from './pages/WishlistDetails/WishlistDetails'
import FriendWishlists from './pages/FriendWishlists/FriendWishlists'
import Friends from './pages/Friends/Friends'
import Login from './pages/Login/Login'
import GiftIdeas from './pages/GiftIdeas/GiftIdeas'
import Notifications from './pages/Notifications/Notifications'

import './styles/global.css'

function ProtectedRoute({ children }) {
  const { user, isLoading } = useAuth()
  if (isLoading) return <main className="main"><p>Загружаем профиль...</p></main>
  return user ? children : <Navigate to="/login" replace />
}

function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <Header />

        <Routes>
          <Route path="/" element={<ProtectedRoute><MyWishlists /></ProtectedRoute>} />
          <Route path="/login" element={<Login />} />
          <Route path="/wishlist/:id" element={<WishlistDetails />} />
          <Route path="/friends/:userId/wishlists" element={<ProtectedRoute><FriendWishlists /></ProtectedRoute>} />
          <Route path="/ideas" element={<ProtectedRoute><GiftIdeas /></ProtectedRoute>} />
          <Route path="/notifications" element={<ProtectedRoute><Notifications /></ProtectedRoute>} />
          <Route path="/friends" element={<ProtectedRoute><Friends /></ProtectedRoute>} />
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  )
}

export default App
