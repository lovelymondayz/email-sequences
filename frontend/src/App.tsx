import { BrowserRouter, Routes, Route } from 'react-router-dom'
import Layout from './components/Layout'
import Sequences from './pages/Sequences'
import SequenceDetail from './pages/SequenceDetail'
import NewSequence from './pages/NewSequence'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout><Sequences /></Layout>} />
        <Route path="/sequences/:id" element={<Layout><SequenceDetail /></Layout>} />
        <Route path="/new" element={<Layout><NewSequence /></Layout>} />
      </Routes>
    </BrowserRouter>
  )
}
