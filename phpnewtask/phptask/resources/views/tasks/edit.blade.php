@extends('layouts.app')

@section('title', 'Edit Task')

@section('content')
    <h1>Edit Task</h1>
    @if ($errors->any())<div class="error"><ul>@foreach ($errors->all() as $error)<li>{{ $error }}</li>@endforeach</ul></div>@endif
    <form method="POST" action="{{ route('tasks.update', $task) }}">
        @csrf
        <label for="title">Title</label>
        <input id="title" name="title" type="text" maxlength="255" value="{{ old('title', $task->title) }}" required autofocus>
        <label><input type="checkbox" name="done" value="1" @checked(old('done', $task->done))> Done</label>
        <p class="actions"><button>Save Changes</button><a class="button secondary" href="{{ route('tasks.index') }}">Cancel</a></p>
    </form>
@endsection
