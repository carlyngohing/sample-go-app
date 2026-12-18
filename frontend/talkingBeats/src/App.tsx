import { Route, Routes } from 'react-router'
import { AuthPanel } from './components/AuthPanel'
import HomePage from './pages/HomePage'
import TopicPage from './pages/TopicPage'
import './App.css'

export default function App() {
  return (
    <>
      <header className="site-header">
        <div className="app-shell header-content">
          <div className="site-title">
            {/*<p className="eyebrow">Music brings us together</p>*/}
            <h1>talkingBeats</h1>
            <p>don't beat the music, talk about it!</p>
          </div>
          <AuthPanel />
        </div>
      </header>
      <main className="app-shell">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/topics/:topicID" element={<TopicPage />} />
        </Routes>
      </main>
    </>
  )
}
