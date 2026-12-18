@extends('layouts.app')

@section('title', 'Add a Task')

@section('content')
    <h1>Add a Task</h1>
    @if ($errors->any())<div class="error"><ul>@foreach ($errors->all() as $error)<li>{{ $error }}</li>@endforeach</ul></div>@endif
    <form method="POST" action="{{ route('tasks.store') }}">
        @csrf
        <label for="title">Title</label>
        <input id="title" name="title" type="text" maxlength="255" value="{{ old('title') }}" required autofocus>
        <p class="actions"><button>Create Task</button><a class="button secondary" href="{{ route('tasks.index') }}">Cancel</a></p>
    </form>
@endsection
