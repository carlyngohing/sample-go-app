export type Post = {
    id: number
    topic_id: number
    author_id: number
    author: string
    title: string
    body: string
    created_at: string
}

export type PostInput = Pick<Post, 'title' | 'body'>