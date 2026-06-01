import { afterEach, describe, expect, it, vi } from 'vitest'
import * as api from './api'

function jsonBody(data: unknown, status = 200, headers?: Record<string, string>) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  })
}

function textBody(text: string, status = 400) {
  return new Response(text, { status, headers: { 'Content-Type': 'text/plain' } })
}

function installFetch(mock: (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>) {
  vi.stubGlobal('fetch', vi.fn(mock))
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('fetchMe', () => {
  it('returns null on 401', async () => {
    installFetch(async () => new Response('', { status: 401 }))
    await expect(api.fetchMe()).resolves.toBeNull()
  })

  it('returns user on 200', async () => {
    installFetch(async () => jsonBody({ id: 'u1', username: 'alice' }))
    await expect(api.fetchMe()).resolves.toEqual({ id: 'u1', username: 'alice' })
  })

  it('throws with server message body', async () => {
    installFetch(async () => textBody('session expired', 500))
    await expect(api.fetchMe()).rejects.toThrow('session expired')
  })

  it('throws status line when body empty', async () => {
    installFetch(async () => new Response('', { status: 502, statusText: 'Bad Gateway' }))
    await expect(api.fetchMe()).rejects.toThrow(/502/)
  })
})

describe('auth', () => {
  it('register posts JSON', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe('/api/auth/register')
      expect(init?.method).toBe('POST')
      expect(init?.credentials).toBe('include')
      expect(JSON.parse(String(init?.body))).toEqual({
        login: 'bob',
        password: 'secret1234',
        password_repeat: 'secret1234',
      })
      return jsonBody({ id: '1', username: 'bob' }, 201)
    })
    await expect(api.register('bob', 'secret1234', 'secret1234')).resolves.toEqual({
      id: '1',
      username: 'bob',
    })
  })

  it('login posts JSON', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe('/api/auth/login')
      expect(JSON.parse(String(init?.body))).toEqual({ login: 'bob', password: 'x' })
      return jsonBody({ id: '1', username: 'bob' })
    })
    await api.login('bob', 'x')
  })

  it('logout posts', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe('/api/auth/logout')
      expect(init?.method).toBe('POST')
      return new Response('', { status: 204 })
    })
    await api.logout()
  })
})

describe('trees', () => {
  it('fetchTrees GET /api/trees', async () => {
    installFetch(async (url) => {
      expect(String(url)).toBe('/api/trees')
      return jsonBody([{ id: 't1', name: 'A', created_at: 'c' }])
    })
    await expect(api.fetchTrees()).resolves.toHaveLength(1)
  })

  it('createTree POST body', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe('/api/trees')
      expect(init?.method).toBe('POST')
      expect(JSON.parse(String(init?.body))).toEqual({ name: 'My tree' })
      return jsonBody({ id: 'tid', name: 'My tree', created_at: 'c' })
    })
    await api.createTree('My tree')
  })

  it('patchTree encodes id and PATCHes', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe('/api/trees/t%2F1/')
      expect(init?.method).toBe('PATCH')
      expect(JSON.parse(String(init?.body))).toEqual({ name: 'Renamed' })
      return jsonBody({ id: 't/1', name: 'Renamed', created_at: 'c' })
    })
    await api.patchTree('t/1', 'Renamed')
  })

  it('deleteTree DELETE', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe('/api/trees/tree-1/')
      expect(init?.method).toBe('DELETE')
      return new Response('', { status: 204 })
    })
    await api.deleteTree('tree-1')
  })
})

describe('people & relationships', () => {
  const tid = 'tree-9'

  it('fetchPeople', async () => {
    installFetch(async (url) => {
      expect(String(url)).toBe(`/api/trees/${tid}/people`)
      return jsonBody([])
    })
    await api.fetchPeople(tid)
  })

  it('fetchPerson encodes id', async () => {
    installFetch(async (url) => {
      expect(String(url)).toContain(encodeURIComponent('p/x'))
      return jsonBody({
        id: 'p/x',
        given_name: 'A',
        family_name: 'B',
        gender: 0,
        birth_date: null,
        death_date: null,
        notes: '',
        photo_path: '',
      })
    })
    const p = await api.fetchPerson(tid, 'p/x')
    expect(p.id).toBe('p/x')
  })

  it('createPerson POST', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe(`/api/trees/${tid}/people`)
      expect(init?.method).toBe('POST')
      expect(JSON.parse(String(init?.body))).toMatchObject({ given_name: 'Ann' })
      return jsonBody({
        id: 'new',
        given_name: 'Ann',
        family_name: '',
        gender: 1,
        birth_date: null,
        death_date: null,
        notes: '',
        photo_path: '',
      })
    })
    await api.createPerson(tid, { given_name: 'Ann', gender: 1 })
  })

  it('patchPerson PATCH', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe(`/api/trees/${tid}/people/p1`)
      expect(init?.method).toBe('PATCH')
      expect(JSON.parse(String(init?.body))).toEqual({ notes: 'n' })
      return jsonBody({
        id: 'p1',
        given_name: 'A',
        family_name: 'B',
        gender: 0,
        birth_date: null,
        death_date: null,
        notes: 'n',
        photo_path: '',
      })
    })
    await api.patchPerson(tid, 'p1', { notes: 'n' })
  })

  it('deletePerson', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe(`/api/trees/${tid}/people/p1`)
      expect(init?.method).toBe('DELETE')
      return new Response('', { status: 204 })
    })
    await api.deletePerson(tid, 'p1')
  })

  it('fetchRelationships', async () => {
    installFetch(async (url) => {
      expect(String(url)).toBe(`/api/trees/${tid}/relationships`)
      return jsonBody([])
    })
    await api.fetchRelationships(tid)
  })

  it('fetchPersonContext', async () => {
    installFetch(async (url) => {
      expect(String(url)).toContain('/people/p1/context')
      return jsonBody({ parents: [], children: [], spouses: [], siblings: [] })
    })
    await api.fetchPersonContext(tid, 'p1')
  })
})

describe('links', () => {
  const tid = 't1'

  it('spouse POST path and body', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toBe(`/api/trees/${tid}/links/spouse`)
      expect(init?.method).toBe('POST')
      expect(JSON.parse(String(init?.body))).toEqual({ person_id: 'a', other_id: 'b' })
      return new Response('', { status: 204 })
    })
    await api.links.spouse(tid, 'a', 'b')
  })

  it('sibling and parent-child DELETE include JSON body', async () => {
    const seen: string[] = []
    installFetch(async (url, init) => {
      seen.push(`${init?.method} ${String(url)}`)
      return new Response('', { status: 204 })
    })
    await api.links.unlinkSibling(tid, 'x', 'y')
    await api.links.unlinkParentChild(tid, 'p', 'c')
    expect(seen.some((s) => s.includes('DELETE') && s.includes('/links/sibling'))).toBe(true)
    expect(seen.some((s) => s.includes('/links/parent-child'))).toBe(true)
  })

  it('motherChild and fatherChild POST', async () => {
    installFetch(async () => new Response('', { status: 204 }))
    await api.links.motherChild(tid, 'm', 'c')
    await api.links.fatherChild(tid, 'f', 'c')
    const f = vi.mocked(fetch)
    expect(f.mock.calls.some((c) => String(c[0]).includes('/links/mother-child'))).toBe(true)
    expect(f.mock.calls.some((c) => String(c[0]).includes('/links/father-child'))).toBe(true)
  })

  it('unlinkSpouse DELETE', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toContain('/links/spouse')
      expect(init?.method).toBe('DELETE')
      return new Response('', { status: 204 })
    })
    await api.links.unlinkSpouse(tid, 'a', 'b')
  })

  it('unlinkMother and unlinkFather DELETE', async () => {
    installFetch(async () => new Response('', { status: 204 }))
    await api.links.unlinkMother(tid, 'm', 'c')
    await api.links.unlinkFather(tid, 'f', 'c')
    const f = vi.mocked(fetch)
    expect(f.mock.calls.some((c) => String(c[0]).includes('/links/mother-child'))).toBe(true)
    expect(f.mock.calls.some((c) => String(c[0]).includes('/links/father-child'))).toBe(true)
  })

  it('unlinkAnyParentChild calls three DELETEs', async () => {
    installFetch(async () => new Response('', { status: 204 }))
    await api.unlinkAnyParentChild(tid, 'p', 'c')
    const f = vi.mocked(fetch)
    expect(f.mock.calls.length).toBe(3)
  })
})

describe('GEDCOM', () => {
  it('exportGedcom triggers anchor download', async () => {
    const revoke = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    const createSpy = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:mock')
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    try {
      installFetch(async (url) => {
        expect(String(url)).toContain('/gedcom/export')
        return new Response(new Blob(['HEAD']), { status: 200, headers: { 'Content-Type': 'application/octet-stream' } })
      })

      await api.exportGedcom('tree-1')

      expect(createSpy).toHaveBeenCalled()
      expect(clickSpy).toHaveBeenCalled()
      expect(revoke).toHaveBeenCalledWith('blob:mock')
    } finally {
      revoke.mockRestore()
      createSpy.mockRestore()
      clickSpy.mockRestore()
    }
  })

  it('importGedcom sends plain text body', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toContain('/gedcom/import')
      expect(init?.method).toBe('POST')
      expect(init?.headers && new Headers(init.headers as HeadersInit).get('Content-Type')).toContain('text/plain')
      expect(init?.body).toBe('0 HEAD\n1 SOUR\n')
      return jsonBody({
        people_created: 1,
        events_created: 0,
        family_events_created: 0,
        families_seen: 0,
        spouse_links: 0,
        parent_links: 0,
        skipped_spouse: 0,
        skipped_parent: 0,
      })
    })
    const file = new File(['0 HEAD\n1 SOUR\n'], 'x.ged', { type: 'text/plain' })
    const st = await api.importGedcom('t1', file)
    expect(st.people_created).toBe(1)
  })
})

describe('attachments', () => {
  it('listAttachments GET', async () => {
    installFetch(async (url) => {
      expect(String(url)).toContain('/people/p1/attachments')
      return jsonBody([])
    })
    await api.listAttachments('t1', 'p1')
  })

  it('uploadAttachment uses FormData', async () => {
    installFetch(async (_url, init) => {
      expect(init?.body).toBeInstanceOf(FormData)
      const fd = init!.body as FormData
      expect(fd.get('file')).toBeInstanceOf(File)
      expect(fd.get('description')).toBe('memo')
      return jsonBody({
        id: 'a1',
        person_id: 'p1',
        original_name: 'x.png',
        mime_type: 'image/png',
        description: 'memo',
        created_at: 'c',
        url: '/u',
      })
    })
    const file = new File([Uint8Array.from([1, 2, 3])], 'x.png', { type: 'image/png' })
    await api.uploadAttachment('t1', 'p1', file, 'memo')
  })

  it('deleteAttachment DELETE encoded id', async () => {
    installFetch(async (url, init) => {
      expect(String(url)).toContain('/attachments/')
      expect(String(url)).toContain(encodeURIComponent('a/b'))
      expect(init?.method).toBe('DELETE')
      return new Response('', { status: 204 })
    })
    await api.deleteAttachment('t1', 'a/b')
  })
})

describe('events', () => {
  it('listPersonEvents, create, patch, delete', async () => {
    const calls: string[] = []
    installFetch(async (url, init) => {
      const u = String(url)
      const m = init?.method ?? 'GET'
      calls.push(`${m} ${u}`)
      if (m === 'GET' && u.includes('/people/p1/events')) return jsonBody([])
      if (m === 'POST' && u.includes('/people/p1/events')) {
        return jsonBody({
          id: 'e1',
          person_id: 'p1',
          event_type: 'BIRT',
          date_text: '',
          place: '',
          notes: '',
          created_at: 'c',
        })
      }
      if (m === 'PATCH' && u.includes('/events/e1')) {
        return jsonBody({
          id: 'e1',
          person_id: 'p1',
          event_type: 'DEAT',
          date_text: '',
          place: '',
          notes: '',
          created_at: 'c',
        })
      }
      if (m === 'DELETE' && u.includes('/events/e1')) return new Response('', { status: 204 })
      return textBody('unexpected ' + u, 500)
    })

    await api.listPersonEvents('t1', 'p1')
    await api.createPersonEvent('t1', 'p1', { event_type: 'BIRT' })
    await api.patchEvent('t1', 'e1', { event_type: 'DEAT' })
    await api.deleteEvent('t1', 'e1')

    expect(calls.some((c) => c.startsWith('GET ') && c.includes('/people/p1/events'))).toBe(true)
    expect(calls.some((c) => c.startsWith('POST ') && c.includes('/people/p1/events'))).toBe(true)
    expect(calls.some((c) => c.startsWith('PATCH ') && c.includes('/events/e1'))).toBe(true)
    expect(calls.some((c) => c.startsWith('DELETE ') && c.includes('/events/e1'))).toBe(true)
  })
})
