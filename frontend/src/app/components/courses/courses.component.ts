import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup } from '@angular/forms';
import { ExternalService } from '../../services/external.service';

interface Course {
  title: string;
  platform: string;
  description: string;
  image: string;
  rating: number;
  seen: boolean;
  seenDate: string;
}

@Component({
  selector: 'app-courses',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './courses.component.html',
  styleUrls: ['./courses.component.css']
})
export class CoursesComponent {
  courses: Course[] = [];
  courseForm: FormGroup;
  loading = false;

  constructor(private fb: FormBuilder, private ext: ExternalService) {
    this.courseForm = this.fb.group({
      title: [''],
      platform: [''],
      seenDate: [''],
      rating: [0]
    });
  }

  async addCourse() {
    this.loading = true;
    const { title, platform, seenDate, rating } = this.courseForm.value;
    const descImg = await this.ext.fetchCourseDetails(title, platform);
    this.courses.unshift({
      title,
      platform,
      description: descImg.description,
      image: descImg.image,
      rating,
      seen: true,
      seenDate
    });
    this.courseForm.reset({ rating: 0 });
    this.loading = false;
  }
}