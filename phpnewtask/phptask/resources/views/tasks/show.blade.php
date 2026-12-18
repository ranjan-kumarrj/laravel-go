@extends('layouts.app')

@section('title', $task->title)

@section('content')
    <h1>{{ $task->title }}</h1>
    <p><strong>Status:</strong> {{ $task->done ? 'Done' : 'Open' }}</p>
    <p class="actions"><a class="button" href="{{ route('tasks.edit', $task) }}">Edit</a><a href="{{ route('tasks.index') }}">Back to List</a></p>
@endsection
