<?php

namespace Database\Seeders;

use App\Models\Task;
use Illuminate\Database\Seeder;

class TaskSeeder extends Seeder
{
    /**
     * Run the database seeds.
     */
    public function run(): void
    {
        Task::query()->insert([
            ['title' => 'Review project requirements', 'done' => false],
            ['title' => 'Set up the development environment', 'done' => true],
            ['title' => 'Create the database schema', 'done' => false],
            ['title' => 'Build the task list page', 'done' => false],
            ['title' => 'Add task creation form', 'done' => true],
            ['title' => 'Implement task editing', 'done' => false],
            ['title' => 'Add task completion toggle', 'done' => false],
            ['title' => 'Create JSON API endpoints', 'done' => true],
            ['title' => 'Write setup documentation', 'done' => false],
            ['title' => 'Check the completed application', 'done' => false],
        ]);
    }
}
