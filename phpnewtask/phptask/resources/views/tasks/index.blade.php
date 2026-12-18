@extends('layouts.app')

@section('title', 'Tasks')

@section('content')
    <div class="toolbar">
        <h1>Tasks</h1>
        <a class="button" href="{{ route('tasks.create') }}">Add New Task</a>
    </div>

    @if ($tasks->isEmpty())
        <p>No tasks yet. Add your first task to get started.</p>
    @else
        <table>
            <thead><tr><th>Title</th><th>Status</th><th>Actions</th></tr></thead>
            <tbody>
            @foreach ($tasks as $task)
                <tr>
                    <td>{{ $task->title }}</td>
                    <td>{{ $task->done ? 'Done' : 'Open' }}</td>
                    <td class="actions">
                        <form class="inline" method="POST" action="{{ route('tasks.toggle', $task) }}">@csrf<button class="{{ $task->done ? 'secondary' : 'success' }}">{{ $task->done ? 'Mark open' : 'Mark done' }}</button></form>
                        <a href="{{ route('tasks.show', $task) }}">View</a>
                        <a href="{{ route('tasks.edit', $task) }}">Edit</a>
                        <form class="inline" method="POST" action="{{ route('tasks.destroy', $task) }}" onsubmit="return confirm('Delete this task?')">@csrf<button class="danger">Delete</button></form>
                    </td>
                </tr>
            @endforeach
            </tbody>
        </table>
    @endif
@endsection
