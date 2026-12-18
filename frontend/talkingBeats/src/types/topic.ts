export type Topic = {
    id: number
    title: string
    author: string
    author_id: number
    description: string
    date_created: string
}

export type TopicInput = Pick<Topic, 'title' | 'description'>
