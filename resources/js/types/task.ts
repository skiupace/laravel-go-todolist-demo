export type TaskState = 'pending' | 'in_progress' | 'done';

export type TaskFilter = 'all' | TaskState;

export interface Task {
    id: number;
    title: string;
    state: TaskState;
    deleted_at?: string | null;
    created_at?: string;
    updated_at?: string;
}

export type UndoAction = { type: 'single'; id: number } | { type: 'batch'; ids: number[] };

export interface ToastNotice {
    kind: 'undo' | 'error';
    message: string;
    undo?: UndoAction;
}
